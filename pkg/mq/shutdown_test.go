package mq

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Close 必须先等消费循环处理完在途消息，再关闭连接。
func TestCloseDrainsInFlightMessageBeforeConnections(t *testing.T) {
	client := &rabbitMQ{
		connections: []*connection{{}},
		consumers:   map[string]struct{}{},
		closeChan:   make(chan struct{}),
	}

	var settled atomic.Bool
	var mu sync.Mutex
	var order []string
	note := func(step string) {
		mu.Lock()
		order = append(order, step)
		mu.Unlock()
	}
	client.shutdown = func(*connection) {
		if !settled.Load() {
			t.Errorf("connection closed before the in-flight message settled")
		}
		note("connection-closed")
	}

	msgs := make(chan amqp.Delivery, 1)
	entered := make(chan struct{})
	release := make(chan struct{})
	client.consumerWG.Add(1)
	go func() {
		defer client.consumerWG.Done()
		_ = client.pump(consumeSpec{
			ctx:     context.Background(),
			autoAck: true,
			handler: func(*Delivery) {
				close(entered)
				<-release
				settled.Store(true)
				note("message-settled")
			},
		}, &consumerSession{msgs: msgs})
	}()

	msgs <- amqp.Delivery{Body: []byte("pending")}
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("handler did not start")
	}

	done := make(chan struct{})
	go func() {
		client.Close()
		close(done)
	}()
	close(release)

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Close did not return after the in-flight message settled")
	}

	mu.Lock()
	got := append([]string(nil), order...)
	mu.Unlock()
	want := []string{"message-settled", "connection-closed"}
	if len(got) != len(want) {
		t.Fatalf("shutdown order = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("shutdown order = %v, want %v", got, want)
		}
	}
}
