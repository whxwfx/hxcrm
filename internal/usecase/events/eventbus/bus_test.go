package eventbus

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/events"
	"github.com/whxwfx/hxgoai-scaffold/pkg/logger"
	"github.com/whxwfx/hxgoai-scaffold/pkg/mq"
)

func testQueue(t *testing.T) mq.MessageQueue {
	t.Helper()
	queue := mq.NewMemory()
	t.Cleanup(func() {
		if life, ok := queue.(mq.MQLifecycle); ok {
			life.Close()
		}
	})
	return queue
}

func waitCount(t *testing.T, got *atomic.Int32, want int32) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for got.Load() < want && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got.Load() != want {
		t.Fatalf("handled %d, want %d", got.Load(), want)
	}
}

func TestPublishAndStop(t *testing.T) {
	bus, err := CreateEventBus(&EventBusConfig{EventProcessTimeout: time.Second}, testQueue(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	var got atomic.Int32
	if err := bus.Subscribe("user.login", events.HandlerFunc(func(context.Context, events.Event) error {
		got.Add(1)
		return nil
	})); err != nil {
		t.Fatal(err)
	}
	if err := bus.Start(context.Background()); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 5; i++ {
		if err := bus.Publish(context.Background(), events.NewAnyEvent("user.login", i)); err != nil {
			t.Fatal(err)
		}
	}
	waitCount(t, &got, 5)
	if err := bus.Stop(); err != nil {
		t.Fatal(err)
	}
	if err := bus.Publish(context.Background(), events.NewAnyEvent("user.login", 0)); err != events.ErrAlreadyClosed {
		t.Fatalf("publish after stop: %v", err)
	}
	if err := bus.Stop(); err != nil {
		t.Fatal(err)
	}
}

func TestPanicIsolated(t *testing.T) {
	bus, err := CreateEventBus(&EventBusConfig{EventProcessTimeout: time.Second}, testQueue(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	ran := make(chan struct{})
	var once sync.Once
	if err := bus.Subscribe("user.login", events.HandlerFunc(func(context.Context, events.Event) error {
		panic("boom")
	})); err != nil {
		t.Fatal(err)
	}
	if err := bus.Subscribe("user.login", events.HandlerFunc(func(context.Context, events.Event) error {
		once.Do(func() { close(ran) })
		return nil
	})); err != nil {
		t.Fatal(err)
	}
	if err := bus.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := bus.Publish(context.Background(), events.NewAnyEvent("user.login", "x")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ran:
	case <-time.After(time.Second):
		t.Fatal("sibling handler did not run")
	}
	if err := bus.Stop(); err != nil {
		t.Fatal(err)
	}
}

func TestHandlerTimeout(t *testing.T) {
	bus, err := CreateEventBus(&EventBusConfig{EventProcessTimeout: 30 * time.Millisecond}, testQueue(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	var once sync.Once
	if err := bus.Subscribe("user.login", events.HandlerFunc(func(ctx context.Context, _ events.Event) error {
		<-ctx.Done()
		once.Do(func() { close(done) })
		return ctx.Err()
	})); err != nil {
		t.Fatal(err)
	}
	if err := bus.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := bus.Publish(context.Background(), events.NewAnyEvent("user.login", "x")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("handler was not cancelled by process timeout")
	}
	if err := bus.Stop(); err != nil {
		t.Fatal(err)
	}
}

func testJournal(t *testing.T) *logger.Config {
	return &logger.Config{OutputPaths: []string{filepath.Join(t.TempDir(), "app.log")}}
}

func TestHandlerRetryThenDrop(t *testing.T) {
	bus, err := CreateEventBus(&EventBusConfig{Journal: testJournal(t), EventProcessTimeout: time.Second}, testQueue(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	if err := bus.Subscribe("user.login", events.HandlerFunc(func(ctx context.Context, _ events.Event) error {
		if logger.RequestID(ctx) != "retry-request" {
			t.Error("request ID lost on delivery")
		}
		calls.Add(1)
		return errors.New("fail")
	})); err != nil {
		t.Fatal(err)
	}
	if err := bus.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := bus.Publish(logger.WithRequestID(context.Background(), "retry-request"), events.NewAnyEvent("user.login", "x")); err != nil {
		t.Fatal(err)
	}
	waitCount(t, &calls, 2)
	time.Sleep(30 * time.Millisecond)
	seen := map[string]int{}
	for _, r := range bus.GetStats().Recent {
		seen[r.Outcome]++
	}
	if seen["retry"] != 1 || seen["rejected"] != 1 || seen["published"] != 1 {
		t.Fatal(seen)
	}
	if calls.Load() != 2 {
		t.Fatalf("handled %d, want one retry then drop", calls.Load())
	}
	if err := bus.Stop(); err != nil {
		t.Fatal(err)
	}
}

func TestCreateEventBusRequiresQueue(t *testing.T) {
	if _, err := CreateEventBus(&EventBusConfig{}, nil, nil); err == nil {
		t.Fatal("event bus without queue should fail")
	}
	bus, err := CreateEventBus(nil, testQueue(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := bus.(*Bus); !ok {
		t.Fatalf("type = %T", bus)
	}
	if err := bus.Close(); err != nil {
		t.Fatal(err)
	}
}

type stubMQ struct {
	mu       sync.Mutex
	queues   []string
	exchange string
	key      string
	body     []byte
}

func (s *stubMQ) DeclareQueue(queueName string, _ mq.DeclareOptions) error {
	s.mu.Lock()
	s.queues = append(s.queues, queueName)
	s.mu.Unlock()
	return nil
}

func (s *stubMQ) GetQueue(string) (*mq.Queue, error) { return &mq.Queue{}, nil }

func (s *stubMQ) PublishSync(_ context.Context, queueName string, body []byte) error {
	s.mu.Lock()
	s.key = queueName
	s.body = append([]byte(nil), body...)
	s.mu.Unlock()
	return nil
}

func (s *stubMQ) PublishToExchange(ctx context.Context, exchange, key string, body []byte) error {
	s.mu.Lock()
	s.exchange = exchange
	s.mu.Unlock()
	return s.PublishSync(ctx, key, body)
}

func (s *stubMQ) Consume(string, string, mq.ConsumeOptions, func(*mq.Delivery)) error {
	return nil
}

func TestPublishUsesQueueName(t *testing.T) {
	stub := &stubMQ{}
	bus, err := CreateEventBus(&EventBusConfig{
		QueuePrefix:         "event_",
		ExchangeName:        "domain.events",
		EventProcessTimeout: time.Second,
	}, stub, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := bus.Subscribe("user.login", events.HandlerFunc(func(context.Context, events.Event) error {
		return nil
	})); err != nil {
		t.Fatal(err)
	}
	if err := bus.Publish(context.Background(), events.NewEvent("user.login", map[string]any{"userId": "u1"}, map[string]any{"trace": "t"})); err != nil {
		t.Fatal(err)
	}

	stub.mu.Lock()
	defer stub.mu.Unlock()
	if len(stub.queues) != 1 || stub.queues[0] != "event_user.login" {
		t.Fatalf("queues = %v", stub.queues)
	}
	if stub.exchange != "domain.events" || stub.key != "event_user.login" {
		t.Fatalf("route = %s %s", stub.exchange, stub.key)
	}
	var message eventMessage
	if err := json.Unmarshal(stub.body, &message); err != nil {
		t.Fatal(err)
	}
	if message.EventType != "user.login" || len(message.Payload) == 0 {
		t.Fatalf("message = %+v", message)
	}
	if err := bus.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestLiveHealthAndHistory(t *testing.T) {
	q := testQueue(t)
	b := newBus(q, EventBusConfig{Journal: testJournal(t)}, nil)
	if err := b.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer b.Stop()
	if b.GetStats().Pending != nil {
		t.Fatal("unknown depth")
	}
	if err := b.Subscribe("sample", events.HandlerFunc(func(context.Context, events.Event) error { return nil })); err != nil {
		t.Fatal(err)
	}
	if !b.GetHealth().Healthy {
		t.Fatal("queue should be healthy")
	}
	ctx := logger.WithRequestID(t.Context(), "trace-1234")
	for i := 0; i < 60; i++ {
		if err := b.Publish(ctx, events.NewAnyEvent("sample", "sensitive")); err != nil {
			t.Fatal(err)
		}
		_ = b.GetStats()
	}
	deadline := time.Now().Add(2 * time.Second)
	for b.GetStats().Consumed < 60 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	st := b.GetStats()
	if st.Consumed != 60 || st.Pending == nil || *st.Pending != 0 || len(st.Recent) != 50 {
		t.Fatalf("unexpected stats %d %v %d", st.Consumed, st.Pending, len(st.Recent))
	}
	for _, r := range st.Recent {
		if r.RequestID != "trace-1234" || r.Event != "sample" {
			t.Fatal(r)
		}
	}
	st.Recent[0].Event = "mutated"
	if b.GetStats().Recent[0].Event != "sample" {
		t.Fatal("shared history")
	}
	q.(mq.MQLifecycle).Close()
	if h := b.GetHealth(); h.Healthy || !h.Running || h.LastError == "" {
		t.Fatal(h)
	}
	if b.GetStats().Pending != nil {
		t.Fatal("reported closed queue as empty")
	}
	if err := b.Stop(); err != nil {
		t.Fatal(err)
	}
	if err := b.Start(ctx); err == nil {
		t.Fatal("reported stopped bus as running")
	}
}

func TestUnsubscribeAndResubscribe(t *testing.T) {
	b := newBus(testQueue(t), EventBusConfig{}, nil)
	defer b.Stop()
	var n atomic.Int32
	h := events.HandlerFunc(func(context.Context, events.Event) error { n.Add(1); return nil })
	for range 2 {
		if err := b.Subscribe("sample", h); err != nil {
			t.Fatal(err)
		}
	}
	if b.GetStats().Subscribers != 1 {
		t.Fatal("duplicate handler")
	}
	if err := b.Unsubscribe("sample", h); err != nil {
		t.Fatal(err)
	}
	if b.GetStats().Subscribers != 0 {
		t.Fatal("still subscribed")
	}
	if err := b.Subscribe("sample", h); err != nil {
		t.Fatal(err)
	}
	if err := b.Publish(t.Context(), events.NewAnyEvent("sample", 1)); err != nil {
		t.Fatal(err)
	}
	waitCount(t, &n, 1)
}

func TestStopContextHonorsDeadlineWhileDraining(t *testing.T) {
	bus := newBus(testQueue(t), EventBusConfig{}, nil)
	started, finish := make(chan struct{}), make(chan struct{})
	if err := bus.Subscribe("block", events.HandlerFunc(func(context.Context, events.Event) error { close(started); <-finish; return nil })); err != nil {
		t.Fatal(err)
	}
	if err := bus.Publish(t.Context(), events.NewAnyEvent("block", true)); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		close(finish)
		t.Fatal("delivery did not start")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	err := bus.StopContext(ctx)
	close(finish)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("stop deadline: %v", err)
	}
	if err := bus.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestMultiHandlerIsolationAndQuarantine(t *testing.T) {
	q := testQueue(t)
	bus := newBus(q, EventBusConfig{}, nil)
	defer bus.Stop()
	var succeeded, failed atomic.Int32
	if err := bus.Subscribe("delivery", events.HandlerFunc(func(context.Context, events.Event) error { succeeded.Add(1); return nil })); err != nil {
		t.Fatal(err)
	}
	if err := bus.Subscribe("delivery", events.HandlerFunc(func(context.Context, events.Event) error { failed.Add(1); return errors.New("retry") })); err != nil {
		t.Fatal(err)
	}
	if err := bus.Publish(t.Context(), events.NewAnyEvent("delivery", "value")); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for {
		if dead, err := q.GetQueue("event_delivery.dead"); err == nil && dead.Messages == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no dead letter")
		}
		time.Sleep(time.Millisecond)
	}
	if succeeded.Load() != 1 || failed.Load() != 2 {
		t.Fatalf("calls successful=%d failed=%d", succeeded.Load(), failed.Load())
	}
}
