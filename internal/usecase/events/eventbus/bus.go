package eventbus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/events"
	"github.com/whxwfx/hxgoai-scaffold/pkg/logger"
	"github.com/whxwfx/hxgoai-scaffold/pkg/mq"
)

// Bus 通过 pkg/mq 发布和消费事件。内存队列与 RabbitMQ 的选择在消息队列内部完成。
// 每个事件类型对应一条队列、一个消费者。
type Bus struct {
	stats          *events.EventStats
	journal        atomic.Pointer[logger.Journal]
	journalFailed  atomic.Bool
	closeErr       error
	health         *events.EventHealth
	handlers       map[string][]events.Handler
	handlersMu     sync.RWMutex
	isStopping     atomic.Bool
	processTimeout time.Duration
	logger         *zap.SugaredLogger

	queue     mq.MessageQueue
	config    EventBusConfig
	consumers map[string]context.CancelFunc
	mu        sync.Mutex
	inflight  sync.WaitGroup
	stopped   chan struct{}
	stopOnce  sync.Once
}

type eventMessage struct {
	ExecutionID string          `json:"execution_id,omitempty"`
	RequestID   string          `json:"request_id,omitempty"`
	EventType   string          `json:"event_type"`
	Payload     json.RawMessage `json:"payload"`
	Meta        map[string]any  `json:"meta,omitempty"`
	Timestamp   time.Time       `json:"timestamp"`
}

func newBus(queue mq.MessageQueue, config EventBusConfig, logger *zap.SugaredLogger) *Bus {
	if config.QueuePrefix == "" {
		config.QueuePrefix = "event_"
	}
	if config.EventProcessTimeout <= 0 {
		config.EventProcessTimeout = defaultProcessTimeout
	}
	return &Bus{
		stats:          events.NewEventStats(),
		health:         events.NewEventHealth(),
		handlers:       make(map[string][]events.Handler),
		processTimeout: config.EventProcessTimeout,
		logger:         logger,
		queue:          queue,
		config:         config,
		consumers:      make(map[string]context.CancelFunc),
		stopped:        make(chan struct{}),
	}
}

func (bus *Bus) logFor(ctx context.Context) *zap.SugaredLogger {
	return logger.FromContext(ctx, bus.logger.Desugar()).Sugar()
}

func (bus *Bus) queueName(eventType string) string {
	return bus.config.QueuePrefix + eventType
}

func (bus *Bus) Publish(ctx context.Context, e events.Event) (result error) {
	bus.mu.Lock()
	if bus.isStopping.Load() {
		bus.mu.Unlock()
		return events.ErrAlreadyClosed
	}
	bus.inflight.Add(1)
	bus.mu.Unlock()
	defer bus.inflight.Done()
	if ctx == nil {
		ctx = context.Background()
	}
	if logger.RequestID(ctx) == "" {
		ctx = logger.WithRequestID(ctx, uuid.NewString())
	}
	start := time.Now()
	kind := ""
	var message eventMessage
	if e != nil {
		kind = e.EventType()
	}
	defer func() {
		outcome := "published"
		if result != nil {
			outcome = "publish_failed"
		}
		bus.record(ctx, kind, outcome, start, message, result)
	}()
	if kind == "" && e != nil {
		bus.stats.IncrementFailed()
		return events.ErrInvalidEventType
	}
	if e == nil {
		bus.stats.IncrementFailed()
		return events.ErrInvalidEvent
	}
	if ctx != nil && ctx.Err() != nil {
		bus.stats.IncrementFailed()
		return ctx.Err()
	}

	payloadBytes, err := json.Marshal(e.Payload())
	if err != nil {
		bus.stats.IncrementFailed()
		return fmt.Errorf("marshal payload failed: %w", err)
	}
	message = eventMessage{
		RequestID:   logger.RequestID(ctx),
		ExecutionID: logger.ExecutionID(ctx),
		EventType:   e.EventType(),
		Payload:     payloadBytes,
		Meta:        e.Meta(),
		Timestamp:   time.Now(),
	}
	if message.Meta == nil {
		message.Meta = make(map[string]any)
	}
	if _, ok := message.Meta["event_id"]; !ok {
		message.Meta["event_id"] = uuid.NewString()
	}
	body, err := json.Marshal(message)
	if err != nil {
		bus.stats.IncrementFailed()
		return fmt.Errorf("marshal event failed: %w", err)
	}

	queue := bus.queueName(e.EventType())
	var publishErr error
	if bus.config.ExchangeName != "" {
		// 路由键与消费队列同名，内存队列会按路由键投递到该队列。
		publishErr = bus.queue.PublishToExchange(ctx, bus.config.ExchangeName, queue, body)
	} else {
		publishErr = bus.queue.PublishSync(ctx, queue, body)
	}
	if publishErr != nil {
		if bus.logger != nil {
			bus.logFor(ctx).Errorw("event publish failed", "event", kind, "error_type", fmt.Sprintf("%T", publishErr))
		}
		bus.stats.IncrementFailed()
		return fmt.Errorf("publish failed: %w", publishErr)
	}
	bus.stats.IncrementPublished()
	return nil
}

// Subscribe 订阅事件，并在该事件类型的队列上启动一个手动确认的消费者。
func (bus *Bus) Subscribe(eventType string, handler events.Handler) error {
	if eventType == "" {
		return events.ErrInvalidEventType
	}
	if handler == nil {
		return events.ErrInvalidHandler
	}
	queue := bus.queueName(eventType)
	if err := bus.queue.DeclareQueue(queue, mq.DeclareOptions{
		Durable:    bus.config.Durable,
		AutoDelete: bus.config.AutoDelete,
	}); err != nil {
		return fmt.Errorf("declare queue failed: %w", err)
	}
	bus.mu.Lock()
	defer bus.mu.Unlock()
	if bus.isStopping.Load() {
		return events.ErrAlreadyClosed
	}
	bus.addHandler(eventType, handler)
	if _, exists := bus.consumers[eventType]; exists {
		return nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	if err := bus.startConsumer(ctx, queue); err != nil {
		cancel()
		bus.removeHandler(eventType, handler)
		return fmt.Errorf("start consumer failed: %w", err)
	}
	bus.consumers[eventType] = cancel
	return nil
}

// Unsubscribe 取消订阅。该事件类型没有剩余处理器时停止消费者。
func (bus *Bus) Unsubscribe(eventType string, handler events.Handler) error {
	bus.mu.Lock()
	defer bus.mu.Unlock()
	if bus.removeHandler(eventType, handler) > 0 {
		return nil
	}
	bus.stopConsumerLocked(eventType)
	return nil
}

func (bus *Bus) stopConsumerLocked(eventType string) {
	cancel, ok := bus.consumers[eventType]
	if !ok {
		return
	}
	cancel()
	delete(bus.consumers, eventType)
}

func (bus *Bus) startConsumer(ctx context.Context, queueName string) error {
	consumerTag := "" // 由 MQ 分配唯一标识，避免立即重新订阅时与退出中的消费者重名。
	// 业务事件不能丢，走手动确认。允许丢失的高吞吐场景把 AutoAck 设为 true。
	return bus.queue.Consume(queueName, consumerTag, mq.ConsumeOptions{Context: ctx}, func(d *mq.Delivery) {
		bus.onDelivery(ctx, queueName, d)
	})
}

func (bus *Bus) onDelivery(ctx context.Context, queueName string, d *mq.Delivery) {
	bus.mu.Lock()
	stopping := bus.isStopping.Load() || ctx.Err() != nil
	if !stopping {
		bus.inflight.Add(1)
	}
	bus.mu.Unlock()
	if stopping {
		_ = d.Nack(false, true)
		return
	}
	defer bus.inflight.Done()
	start := time.Now()
	kind := ""
	success, retryable := false, false
	var message eventMessage
	var failure error
	defer func() {
		outcome, err := bus.settle(ctx, queueName, d, success, retryable)
		if err != nil {
			outcome = "settlement_failed"
			failure = err
			bus.stats.IncrementFailed()
		} else if success {
			bus.stats.IncrementConsumed()
		}
		bus.record(ctx, kind, outcome, start, message, failure)
	}()

	if err := json.Unmarshal(d.Body(), &message); err != nil {
		bus.stats.IncrementFailed()
		if bus.logger != nil {
			bus.logFor(ctx).Error("discard invalid event message")
		}
		return
	}

	if message.EventType == "" || bus.queueName(message.EventType) != queueName {
		bus.stats.IncrementFailed()
		return
	}
	kind = message.EventType
	ctx = logger.WithRequestID(ctx, message.RequestID)
	ctx = logger.WithExecutionID(ctx, message.ExecutionID)
	if logger.RequestID(ctx) == "" {
		ctx = logger.WithRequestID(ctx, uuid.NewString())
	}
	var payload any
	if len(message.Payload) > 0 {
		if err := json.Unmarshal(message.Payload, &payload); err != nil {
			bus.stats.IncrementFailed()
			if bus.logger != nil {
				bus.logFor(ctx).Error("discard invalid event payload")
			}
			return
		}
	}

	meta := message.Meta
	if meta == nil {
		meta = make(map[string]any)
	}
	if !message.Timestamp.IsZero() {
		if _, exists := meta["timestamp"]; !exists {
			meta["timestamp"] = message.Timestamp
		}
	}

	failure, retryable = bus.dispatch(ctx, events.NewEvent(message.EventType, payload, meta))
	success = failure == nil
}

func (bus *Bus) Start(ctx context.Context) error {
	bus.mu.Lock()
	if bus.isStopping.Load() {
		bus.mu.Unlock()
		return events.ErrAlreadyClosed
	}
	if bus.health.Snapshot().Running {
		bus.mu.Unlock()
		return events.ErrAlreadyStarted
	}
	if bus.config.Journal != nil {
		j, err := logger.OpenJournal(*bus.config.Journal, "events")
		if err != nil {
			bus.mu.Unlock()
			return fmt.Errorf("open event journal: %w", err)
		}
		bus.journal.Store(j)
	}
	bus.health.Mark(true, true, "")
	bus.mu.Unlock()
	if ctx != nil {
		go func() {
			select {
			case <-ctx.Done():
				_ = bus.Stop()
			case <-bus.stopped:
			}
		}()
	}
	return nil
}

func (bus *Bus) Stop() error { return bus.StopContext(context.Background()) }

// StopContext cancels consumers once. Even after a caller times out, journal
// cleanup waits for all admitted publishers and handlers to return.
func (bus *Bus) StopContext(ctx context.Context) error {
	bus.stopOnce.Do(func() {
		bus.mu.Lock()
		bus.isStopping.Store(true)
		for eventType := range bus.consumers {
			bus.stopConsumerLocked(eventType)
		}
		bus.handlersMu.Lock()
		clear(bus.handlers)
		atomic.StoreInt64(&bus.stats.Subscribers, 0)
		bus.handlersMu.Unlock()
		bus.mu.Unlock()
		go func() {
			defer close(bus.stopped)
			bus.inflight.Wait()
			if j := bus.journal.Load(); j != nil {
				bus.closeErr = j.Close()
			}
			bus.health.Mark(false, false, "")
		}()
	})
	select {
	case <-bus.stopped:
		return bus.closeErr
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (bus *Bus) Close() error {
	return bus.Stop()
}

// Copy terminal failures to a durable quarantine queue before acknowledging.
// Publishing explicitly preserves the declaration of existing RabbitMQ queues.
func (bus *Bus) settle(ctx context.Context, queue string, d *mq.Delivery, success, retryable bool) (string, error) {
	if success {
		return d.Finish(true, false)
	}
	if ctx.Err() != nil || retryable && !d.Redelivered() {
		return "retry", d.Nack(false, true)
	}
	dead := queue + ".dead"
	save, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	err := bus.queue.DeclareQueue(dead, mq.DeclareOptions{Durable: true})
	if err == nil {
		err = bus.queue.PublishSync(save, dead, d.Body())
	}
	if err != nil {
		select {
		case <-ctx.Done():
		case <-time.After(250 * time.Millisecond):
		}
		return "retry", errors.Join(err, d.Nack(false, true))
	}
	return "rejected", d.Ack(false)
}
