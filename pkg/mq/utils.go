package mq

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"net/url"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

func tableToAmqp(table Table) amqp.Table {
	if len(table) == 0 {
		return nil
	}
	result := make(amqp.Table, len(table))
	maps.Copy(result, table)
	return result
}

func copyTable(table Table) Table {
	if table == nil {
		return nil
	}
	out := make(Table, len(table))
	maps.Copy(out, table)
	return out
}

func queueFromAMQP(q amqp.Queue) *Queue {
	return &Queue{
		Name:      q.Name,
		Messages:  q.Messages,
		Consumers: q.Consumers,
	}
}

func newAMQPDelivery(msg amqp.Delivery, autoAck bool) *Delivery {
	body := append([]byte(nil), msg.Body...)
	hdr := make(Table)
	if msg.Headers != nil {
		maps.Copy(hdr, msg.Headers)
	}
	d := &Delivery{
		body:        body,
		headers:     hdr,
		contentType: msg.ContentType,
		consumerTag: msg.ConsumerTag,
		deliveryTag: msg.DeliveryTag,
		redelivered: msg.Redelivered,
		exchange:    msg.Exchange,
		routingKey:  msg.RoutingKey,
		timestamp:   msg.Timestamp,
	}
	if autoAck {
		// 代理已经确认。再调用通道上的 Ack 会把通道关掉，所以这里变成空操作。
		d.ackFn = func(bool) error { return nil }
		d.nackFn = func(bool, bool) error { return nil }
		d.rejectFn = func(bool) error { return nil }
		_ = d.Ack(false)
		return d
	}
	d.ackFn = msg.Ack
	d.nackFn = msg.Nack
	d.rejectFn = msg.Reject
	return d
}

func cloneBody(body []byte) []byte {
	if body == nil {
		return nil
	}
	return append([]byte(nil), body...)
}

func newMessageID() string {
	return uuid.NewString()
}

// redactURL 去掉地址里的密码，避免连接日志把凭据打出来。
func redactURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.User == nil {
		return raw
	}
	parsed.User = url.UserPassword(parsed.User.Username(), "****")
	return parsed.String()
}

// backoffDelay 计算第 attempt 次重连的等待（从 1 开始），带上限和少量抖动。
func backoffDelay(attempt int, base time.Duration, maxRetries int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if base <= 0 {
		base = defaultConfig.ReconnectDelay
	}
	steps := maxRetries
	if steps <= 0 {
		steps = defaultConfig.MaxRetries
	}
	if steps > 6 {
		steps = 6
	}
	ceiling := base * time.Duration(int64(1)<<(steps-1))
	if ceiling > maxReconnectDelay || ceiling <= 0 {
		ceiling = maxReconnectDelay
	}
	shift := attempt - 1
	if shift > 6 {
		shift = 6
	}
	delay := base * time.Duration(int64(1)<<shift)
	if delay > ceiling || delay <= 0 {
		delay = ceiling
	}
	jitter := time.Duration(rand.Int64N(int64(delay)/5 + 1))
	return delay + jitter
}

func publishProperties(body []byte) amqp.Publishing {
	return amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Timestamp:    time.Now().UTC(),
		MessageId:    newMessageID(),
		AppId:        appID,
		Body:         cloneBody(body),
	}
}

func unroutableError(ret amqp.Return) error {
	return fmt.Errorf("%w: exchange=%q key=%q reply=%s", ErrUnroutable, ret.Exchange, ret.RoutingKey, ret.ReplyText)
}

// ensureDeadline 在 ctx 没有截止时间时补上 fallback，避免确认一直等下去。
// ctx 为空时从 Background 起算。调用方负责执行 cancel。
func ensureDeadline(ctx context.Context, fallback time.Duration) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, ok := ctx.Deadline(); ok || fallback <= 0 {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, fallback)
}

func publishWaitErr(ctx context.Context) error {
	err := ctx.Err()
	if err == nil || errors.Is(err, context.DeadlineExceeded) {
		return ErrPublishTimeout
	}
	return err
}
