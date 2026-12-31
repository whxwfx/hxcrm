package eventbus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
	"time"

	"go.uber.org/zap"

	"github.com/whxwfx/hxgoai-scaffold/pkg/logger"
	"github.com/whxwfx/hxgoai-scaffold/pkg/mq"

	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/events"
)

const defaultProcessTimeout = 30 * time.Second

func (bus *Bus) addHandler(eventType string, handler events.Handler) {
	bus.handlersMu.Lock()
	defer bus.handlersMu.Unlock()
	for _, existing := range bus.handlers[eventType] {
		if sameHandler(existing, handler) {
			return
		}
	}
	bus.handlers[eventType] = append(bus.handlers[eventType], handler)
	atomic.AddInt64(&bus.stats.Subscribers, 1)
}

// removeHandler 移除订阅者，并返回该事件类型剩余的处理器数量。
func (bus *Bus) removeHandler(eventType string, handler events.Handler) int {
	bus.handlersMu.Lock()
	defer bus.handlersMu.Unlock()
	handlers := bus.handlers[eventType]
	if len(handlers) == 0 {
		return 0
	}
	kept := make([]events.Handler, 0, len(handlers))
	for _, existing := range handlers {
		if !sameHandler(existing, handler) {
			kept = append(kept, existing)
		}
	}
	removed := len(handlers) - len(kept)
	if removed > 0 {
		atomic.AddInt64(&bus.stats.Subscribers, -int64(removed))
	}
	if len(kept) == 0 {
		delete(bus.handlers, eventType)
		return 0
	}
	bus.handlers[eventType] = kept
	return len(kept)
}

func sameHandler(a, b events.Handler) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	av := reflect.ValueOf(a)
	bv := reflect.ValueOf(b)
	if av.Type() != bv.Type() || !av.Type().Comparable() {
		return false
	}
	return a == b
}

func (bus *Bus) snapshot(eventType string) []events.Handler {
	bus.handlersMu.RLock()
	defer bus.handlersMu.RUnlock()
	src := bus.handlers[eventType]
	if len(src) == 0 {
		return nil
	}
	out := make([]events.Handler, len(src))
	copy(out, src)
	return out
}

// dispatch 把事件交给当前订阅者。单个订阅者在当前 goroutine 执行；多个订阅者并行，互不影响。
func (bus *Bus) dispatch(ctx context.Context, e events.Event) (error, bool) {
	handlers := bus.snapshot(e.EventType())
	if len(handlers) == 0 {
		bus.stats.IncrementFailed()
		if bus.logger != nil {
			bus.logFor(ctx).Warnf("event %s has no subscriber", e.EventType())
		}
		return events.ErrInvalidHandler, false
	}
	if ctx == nil {
		ctx = context.Background()
	}

	var err error
	if len(handlers) == 1 {
		err = bus.invoke(ctx, handlers[0], e)
	} else {
		errs := make([]error, len(handlers))
		var wg sync.WaitGroup
		for i, handler := range handlers {
			wg.Go(func() {
				errs[i] = bus.invoke(ctx, handler, e)
				if errs[i] != nil && ctx.Err() == nil {
					errs[i] = bus.invoke(ctx, handler, e)
				}
			})
		}
		wg.Wait()
		err = errors.Join(errs...)
	}
	if err != nil {
		bus.stats.IncrementFailed()
		return err, len(handlers) == 1
	}

	return nil, false
}

func (bus *Bus) invoke(ctx context.Context, handler events.Handler, e events.Event) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New("event handler panic")
			if bus.logger != nil {
				bus.logFor(ctx).Errorw("event handler panic", "event", e.EventType())
			}
		}
	}()

	hctx := ctx
	cancel := func() {}
	if bus.processTimeout > 0 {
		hctx, cancel = context.WithTimeout(ctx, bus.processTimeout)
	}
	defer cancel()
	err = handler.Handle(hctx, e)
	if err == nil && errors.Is(hctx.Err(), context.DeadlineExceeded) {
		err = hctx.Err()
	}
	if err != nil && bus.logger != nil {
		bus.logFor(ctx).Errorw("event handler failed", "event", e.EventType(), "error_type", fmt.Sprintf("%T", err))
	}
	return err
}

func (bus *Bus) record(ctx context.Context, kind, outcome string, start time.Time, envelope eventMessage, failure error) {
	now := time.Now()
	duration := now.Sub(start).Milliseconds()
	if bus.config.Observe != nil {
		replayOf, _ := envelope.Meta["replay_of"].(string)
		reason := ""
		switch {
		case errors.Is(failure, context.DeadlineExceeded):
			reason = "timeout"
		case errors.Is(failure, context.Canceled):
			reason = "canceled"
		case outcome == "settlement_failed":
			reason = "settlement_failed"
		case outcome == "publish_failed":
			reason = "publish_failed"
		case outcome == "rejected" && failure == nil:
			reason = "invalid_message"
		case errors.Is(failure, events.ErrInvalidHandler):
			reason = "no_handler"
		case failure != nil:
			reason = "handler_failed"
		}
		bus.config.Observe(ctx, events.Activity{
			EventRecord: events.EventRecord{At: now, Event: kind, Outcome: outcome, DurationMs: duration,
				RequestID: logger.RequestID(ctx), ExecutionID: logger.ExecutionID(ctx)},
			Payload: envelope.Payload, ReplayOf: replayOf, Reason: reason,
		})
	}
	if j := bus.journal.Load(); j != nil {
		err := j.Append(now, zap.String("event", kind), zap.String("outcome", outcome),
			zap.String("request_id", logger.RequestID(ctx)), zap.String("execution_id", logger.ExecutionID(ctx)), zap.Int64("duration_ms", duration))
		bus.journalFailed.Store(err != nil)
		if err != nil && bus.logger != nil {
			bus.logFor(ctx).Errorw("event journal write failed", "error", err)
		}
	}
	if bus.logger != nil {
		message := "event activity"
		switch outcome {
		case "published":
			message = "event published"
		case "consumed":
			message = "event processed"
		}
		l := bus.logFor(ctx)
		write := l.Infow
		switch outcome {
		case "retry":
			write = l.Warnw
		case "rejected", "settlement_failed", "publish_failed":
			write = l.Errorw
		}
		write(message, "event", kind, "outcome", outcome, "duration_ms", duration)
	}
}

func (bus *Bus) queues() []string {
	bus.mu.Lock()
	defer bus.mu.Unlock()
	names := make([]string, 0, len(bus.consumers))
	for kind := range bus.consumers {
		names = append(names, bus.queueName(kind))
	}
	return names
}

// GetStats 返回独立快照，不持有总线锁访问 MQ。
func (bus *Bus) GetStats() *events.EventStats {
	s := bus.stats
	out := &events.EventStats{Published: atomic.LoadInt64(&s.Published), Consumed: atomic.LoadInt64(&s.Consumed), Failed: atomic.LoadInt64(&s.Failed), Subscribers: atomic.LoadInt64(&s.Subscribers)}
	if j := bus.journal.Load(); j != nil {
		err := j.Recent(func(line json.RawMessage) bool {
			var r events.EventRecord
			if json.Unmarshal(line, &r) == nil && !r.At.IsZero() && r.Outcome != "" {
				out.Recent = append(out.Recent, r)
			}
			return len(out.Recent) < 50
		})
		if err != nil {
			out.HistoryError = err
			if bus.logger != nil {
				bus.logger.Errorw("event journal read failed", "error", err)
			}
		}
	}
	out.Pending = bus.Pending()
	return out
}

// Pending probes subscribed queues without scanning the event journal.
func (bus *Bus) Pending() *int64 {
	names := bus.queues()
	if len(names) == 0 {
		return nil
	}
	var pending int64
	for _, name := range names {
		q, err := bus.queue.GetQueue(name)
		if err != nil || q == nil {
			return nil
		}
		pending += int64(q.Messages)
	}
	return &pending
}

func (bus *Bus) GetHealth() *events.EventHealth {
	h := bus.health.Snapshot()
	h.CheckedAt = time.Now()
	if !h.Running || bus.isStopping.Load() {
		h.Running = false
		h.Healthy = false
		return h
	}
	if bus.journalFailed.Load() {
		h.Mark(false, true, "event journal unavailable")
		return h
	}
	if probe, ok := bus.queue.(interface{ HealthCheck() mq.HealthCheckResult }); ok {
		state := probe.HealthCheck()
		if state.Closed || state.AvailableConnections == 0 {
			h.Mark(false, true, "message queue unavailable")
			return h
		}
	}
	for _, name := range bus.queues() {
		q, err := bus.queue.GetQueue(name)
		if err != nil || q == nil || q.Consumers == 0 {
			h.Mark(false, true, "event consumer unavailable")
			return h
		}
	}
	return h
}
