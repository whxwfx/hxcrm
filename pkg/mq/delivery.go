package mq

import (
	"log"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
)

// Delivery 是从队列取出的一条消息。Ack、Nack、Reject 只会生效一次，重复调用不会再打到通道上。
type Delivery struct {
	body        []byte
	headers     Table
	contentType string
	consumerTag string
	deliveryTag uint64
	redelivered bool
	exchange    string
	routingKey  string
	timestamp   time.Time

	ackFn    func(multiple bool) error
	nackFn   func(multiple, requeue bool) error
	rejectFn func(requeue bool) error

	once    sync.Once
	settled atomic.Bool
}

func (d *Delivery) Body() []byte {
	return d.body
}

func (d *Delivery) Headers() Table {
	if d.headers == nil {
		return Table{}
	}
	return d.headers
}

func (d *Delivery) ContentType() string {
	return d.contentType
}

func (d *Delivery) ConsumerTag() string {
	return d.consumerTag
}

func (d *Delivery) DeliveryTag() uint64 {
	return d.deliveryTag
}

func (d *Delivery) Redelivered() bool {
	return d.redelivered
}

func (d *Delivery) Exchange() string {
	return d.exchange
}

func (d *Delivery) RoutingKey() string {
	return d.routingKey
}

func (d *Delivery) Timestamp() time.Time {
	return d.timestamp
}

// Ack 确认消息。multiple 为 true 时，代理会一并确认同一通道上不大于该投递标签的消息。
func (d *Delivery) Ack(multiple bool) error {
	return d.settle(func() error {
		if d.ackFn != nil {
			return d.ackFn(multiple)
		}
		return nil
	})
}

// Nack 拒绝消息。requeue 为 true 时消息回到队列，并在下次投递标记为重新投递。
func (d *Delivery) Nack(multiple, requeue bool) error {
	return d.settle(func() error {
		if d.nackFn != nil {
			return d.nackFn(multiple, requeue)
		}
		return nil
	})
}

// Reject 拒绝单条消息。
func (d *Delivery) Reject(requeue bool) error {
	return d.settle(func() error {
		if d.rejectFn != nil {
			return d.rejectFn(requeue)
		}
		return nil
	})
}

func (d *Delivery) settle(fn func() error) error {
	var err error
	d.once.Do(func() {
		defer d.settled.Store(true)
		err = fn()
	})
	return err
}

func (d *Delivery) acked() bool {
	return d.settled.Load()
}

// invokeHandler 执行业务回调。回调 panic 时，未确认的消息按“首次重新入队、再次丢弃”处理，避免拖垮通道。
func invokeHandler(handler func(*Delivery), d *Delivery) {
	defer func() {
		recovered := recover()
		if recovered == nil {
			return
		}
		log.Printf("mq handler panic: %v\n%s", recovered, debug.Stack())
		if d.acked() {
			return
		}
		_ = d.Nack(false, !d.Redelivered())
	}()
	handler(d)
}

// Finish 根据处理结果确认消息。可重试的失败只重新入队一次，之后交由代理拒收。
func (d *Delivery) Finish(success, retryable bool) (string, error) {
	if success {
		return "consumed", d.Ack(false)
	}
	if retryable && !d.Redelivered() {
		return "retry", d.Nack(false, true)
	}
	return "rejected", d.Reject(false)
}
