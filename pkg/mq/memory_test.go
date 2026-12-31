package mq

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func timeoutCtx(t *testing.T, d time.Duration) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), d)
	t.Cleanup(cancel)
	return ctx
}

func TestDeliveryAckIsIdempotent(t *testing.T) {
	var calls atomic.Int32
	d := &Delivery{
		ackFn: func(bool) error {
			calls.Add(1)
			return nil
		},
		nackFn: func(bool, bool) error {
			t.Fatal("nack should not run after ack")
			return nil
		},
	}
	if err := d.Ack(false); err != nil {
		t.Fatal(err)
	}
	if err := d.Ack(true); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Fatalf("ack calls = %d", calls.Load())
	}
	if !d.acked() {
		t.Fatal("delivery should be settled")
	}
}

func TestBackoffDelayIsCapped(t *testing.T) {
	first := backoffDelay(1, time.Second, 5)
	if first < time.Second || first > time.Second+200*time.Millisecond+time.Millisecond {
		t.Fatalf("first delay = %s", first)
	}
	later := backoffDelay(30, time.Second, 5)
	limit := maxReconnectDelay + maxReconnectDelay/5 + time.Millisecond
	if later > limit {
		t.Fatalf("later delay = %s, limit %s", later, limit)
	}
}

func TestRedactURLHidesPassword(t *testing.T) {
	got := redactURL("amqp://admin:secret@localhost:5672/vhost")
	if strings.Contains(got, "secret") {
		t.Fatalf("password leaked: %s", got)
	}
	if !strings.Contains(got, "admin") || !strings.Contains(got, "localhost") {
		t.Fatalf("redacted url = %s", got)
	}
}

func TestMemoryPublishConsumeAck(t *testing.T) {
	m := newMemoryMQWith(8, time.Second)
	defer m.Close()
	if err := m.DeclareQueue("jobs", DeclareOptions{Durable: true}); err != nil {
		t.Fatal(err)
	}
	body := []byte("payload")
	if err := m.PublishSync(timeoutCtx(t, time.Second), "jobs", body); err != nil {
		t.Fatal(err)
	}
	body[0] = 'X'

	got := make(chan []byte, 1)
	err := m.Consume("jobs", "worker", ConsumeOptions{}, func(d *Delivery) {
		got <- append([]byte(nil), d.Body()...)
		if err := d.Ack(false); err != nil {
			t.Errorf("ack: %v", err)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case msg := <-got:
		if string(msg) != "payload" {
			t.Fatalf("body = %q", msg)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for delivery")
	}

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		info, err := m.GetQueue("jobs")
		if err != nil {
			t.Fatal(err)
		}
		if info.Messages == 0 && info.Consumers == 1 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("message was not acked")
}

func TestMemoryNackRequeueThenDrop(t *testing.T) {
	m := newMemoryMQWith(8, time.Second)
	defer m.Close()
	if err := m.DeclareQueue("jobs", DeclareOptions{Durable: true}); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	done := make(chan struct{})
	err := m.Consume("jobs", "worker", ConsumeOptions{}, func(d *Delivery) {
		n := calls.Add(1)
		switch n {
		case 1:
			if d.Redelivered() {
				t.Errorf("first delivery should be original")
			}
			if err := d.Nack(false, true); err != nil {
				t.Errorf("nack: %v", err)
			}
		default:
			if !d.Redelivered() {
				t.Errorf("second delivery should be redelivered")
			}
			if err := d.Nack(false, false); err != nil {
				t.Errorf("nack: %v", err)
			}
			close(done)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.PublishSync(timeoutCtx(t, time.Second), "jobs", []byte("once")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for redelivery")
	}
	if calls.Load() != 2 {
		t.Fatalf("deliveries = %d", calls.Load())
	}
}

func TestMemoryUnsettleRequeues(t *testing.T) {
	m := newMemoryMQWith(8, time.Second)
	defer m.Close()
	if err := m.DeclareQueue("jobs", DeclareOptions{}); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	var calls atomic.Int32
	if err := m.Consume("jobs", "worker", ConsumeOptions{}, func(d *Delivery) {
		if calls.Add(1) == 1 {
			return
		}
		if !d.Redelivered() {
			t.Errorf("retry should be marked redelivered")
		}
		_ = d.Ack(false)
		close(done)
	}); err != nil {
		t.Fatal(err)
	}
	if err := m.PublishSync(timeoutCtx(t, time.Second), "jobs", []byte("retry")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for implicit requeue")
	}
}

func TestMemoryHandlerPanicRedeliversOnce(t *testing.T) {
	m := newMemoryMQWith(8, time.Second)
	defer m.Close()
	if err := m.DeclareQueue("jobs", DeclareOptions{Durable: true}); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	var calls atomic.Int32
	if err := m.Consume("jobs", "worker", ConsumeOptions{}, func(d *Delivery) {
		if calls.Add(1) == 1 {
			panic("boom")
		}
		if !d.Redelivered() {
			t.Errorf("panic retry should be redelivered")
		}
		_ = d.Ack(false)
		close(done)
	}); err != nil {
		t.Fatal(err)
	}
	if err := m.PublishSync(timeoutCtx(t, time.Second), "jobs", []byte("panic")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("consumer did not recover from panic")
	}
}

func TestMemoryPublishTimeoutAndClose(t *testing.T) {
	m := newMemoryMQWith(1, time.Second)
	if err := m.DeclareQueue("jobs", DeclareOptions{Durable: true}); err != nil {
		t.Fatal(err)
	}
	if err := m.PublishSync(timeoutCtx(t, time.Second), "jobs", []byte("a")); err != nil {
		t.Fatal(err)
	}
	err := m.PublishSync(timeoutCtx(t, 20*time.Millisecond), "jobs", []byte("b"))
	if !errors.Is(err, ErrPublishTimeout) {
		t.Fatalf("err = %v", err)
	}

	blocked := make(chan error, 1)
	blockCtx := timeoutCtx(t, time.Second)
	go func() {
		blocked <- m.PublishSync(blockCtx, "jobs", []byte("c"))
	}()
	time.Sleep(20 * time.Millisecond)
	m.Close()
	select {
	case err := <-blocked:
		if !errors.Is(err, ErrClosed) {
			t.Fatalf("err = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("close did not unblock publish")
	}
	if err := m.PublishSync(timeoutCtx(t, time.Second), "jobs", []byte("d")); !errors.Is(err, ErrClosed) {
		t.Fatalf("publish after close = %v", err)
	}
	if err := m.WaitForConnection(timeoutCtx(t, time.Second)); !errors.Is(err, ErrClosed) {
		t.Fatalf("wait after close = %v", err)
	}
}

func TestMemoryExclusiveAndDuplicateConsumer(t *testing.T) {
	m := newMemoryMQWith(4, time.Second)
	defer m.Close()
	if err := m.DeclareQueue("jobs", DeclareOptions{}); err != nil {
		t.Fatal(err)
	}
	if err := m.Consume("jobs", "worker", ConsumeOptions{Exclusive: true}, func(*Delivery) {}); err != nil {
		t.Fatal(err)
	}
	err := m.Consume("jobs", "other", ConsumeOptions{}, func(*Delivery) {})
	if err == nil {
		t.Fatal("expected exclusive consumer to reject the second consumer")
	}
	err = m.Consume("jobs", "worker", ConsumeOptions{}, func(*Delivery) {})
	if !errors.Is(err, ErrConsumerExists) {
		t.Fatalf("err = %v", err)
	}
}

func TestMemoryExchangeRoutingAndMissingQueue(t *testing.T) {
	m := newMemoryMQ()
	defer m.Close()
	if err := m.PublishSync(timeoutCtx(t, time.Second), "missing", []byte("x")); !errors.Is(err, ErrQueueNotExists) {
		t.Fatalf("err = %v", err)
	}
	if err := m.DeclareQueue("", DeclareOptions{Durable: true}); err == nil {
		t.Fatal("empty queue name should fail")
	}
	if err := m.DeclareQueue("jobs", DeclareOptions{Durable: true}); err != nil {
		t.Fatal(err)
	}
	if err := m.DeclareQueue("jobs", DeclareOptions{AutoDelete: true}); err != nil {
		t.Fatal(err)
	}
	got := make(chan struct{})
	if err := m.Consume("jobs", "worker", ConsumeOptions{}, func(d *Delivery) {
		if string(d.Body()) != "via-exchange" {
			t.Errorf("body = %q", d.Body())
		}
		_ = d.Ack(false)
		close(got)
	}); err != nil {
		t.Fatal(err)
	}
	if err := m.PublishToExchange(timeoutCtx(t, time.Second), "ex", "jobs", []byte("via-exchange")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-got:
	case <-time.After(time.Second):
		t.Fatal("exchange publish was not delivered")
	}
	health := m.HealthCheck()
	if health.Closed || health.AvailableConnections != 1 || health.Queues != 1 {
		t.Fatalf("health = %+v", health)
	}
}

func TestMemoryConcurrentPublish(t *testing.T) {
	m := newMemoryMQWith(64, 2*time.Second)
	defer m.Close()
	if err := m.DeclareQueue("jobs", DeclareOptions{Durable: true}); err != nil {
		t.Fatal(err)
	}
	const total = 100
	var got atomic.Int32
	done := make(chan struct{})
	if err := m.Consume("jobs", "worker", ConsumeOptions{}, func(d *Delivery) {
		if err := d.Ack(false); err != nil {
			t.Errorf("ack: %v", err)
		}
		if got.Add(1) == total {
			close(done)
		}
	}); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := m.PublishSync(context.Background(), "jobs", []byte("m")); err != nil {
				t.Errorf("publish: %v", err)
			}
		}()
	}
	wg.Wait()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("got %d/%d", got.Load(), total)
	}
}

func TestMemoryAutoAckDoesNotRedeliver(t *testing.T) {
	m := newMemoryMQWith(8, time.Second)
	defer m.Close()
	if err := m.DeclareQueue("jobs", DeclareOptions{}); err != nil {
		t.Fatal(err)
	}
	got := make(chan struct{})
	var calls atomic.Int32
	if err := m.Consume("jobs", "worker", ConsumeOptions{AutoAck: true}, func(*Delivery) {
		if calls.Add(1) == 1 {
			close(got)
		}
	}); err != nil {
		t.Fatal(err)
	}
	if err := m.PublishSync(timeoutCtx(t, time.Second), "jobs", []byte("fast")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-got:
	case <-time.After(time.Second):
		t.Fatal("auto-ack delivery did not arrive")
	}
	time.Sleep(30 * time.Millisecond)
	if calls.Load() != 1 {
		t.Fatalf("deliveries = %d", calls.Load())
	}
}

func TestRabbitStartupFailureNeverReturnsMemory(t *testing.T) {
	q, err := NewMQ(&Config{URL: "invalid-scheme://invalid", PoolSize: 1, ConnectTimeout: 10 * time.Millisecond})
	if q != nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("queue=%T error=%v", q, err)
	}
}

func TestUnsettledDeliveryReservesQueueCapacity(t *testing.T) {
	m := newMemoryMQWith(1, time.Second)
	defer m.Close()
	if err := m.DeclareQueue("jobs", DeclareOptions{}); err != nil {
		t.Fatal(err)
	}
	if err := m.PublishSync(t.Context(), "jobs", []byte("first")); err != nil {
		t.Fatal(err)
	}
	q := m.queues["jobs"]
	msg, err := q.pop(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	d := newMemoryDelivery(q, msg, "consumer")
	if err := m.PublishSync(timeoutCtx(t, 10*time.Millisecond), "jobs", []byte("second")); !errors.Is(err, ErrPublishTimeout) {
		t.Fatalf("lost reservation: %v", err)
	}
	if err := d.Nack(false, true); err != nil {
		t.Fatal(err)
	}
	info, err := m.GetQueue("jobs")
	if err != nil || info.Messages != 1 {
		t.Fatalf("unexpected queue state %+v %v", info, err)
	}
}
