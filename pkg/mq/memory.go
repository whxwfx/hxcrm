package mq

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// memoryMQ 在进程内复现队列、手动确认和重新入队，供本地显式配置使用。
type memoryMQ struct {
	queues         map[string]*memoryQueue
	queuesMu       sync.RWMutex
	closed         atomic.Bool
	closeOnce      sync.Once
	closeChan      chan struct{}
	publishTimeout time.Duration
	capacity       int
	consumerWG     sync.WaitGroup
}

type memoryQueue struct {
	mu         sync.Mutex
	cond       *sync.Cond
	name       string
	buf        []*memoryMessage
	pending    int // 为手动确认和重投保留槽位
	capacity   int
	consumers  map[string]bool
	durable    bool
	autoDelete bool
	exclusive  bool
	created    time.Time
	closed     bool
}

type memoryMessage struct {
	body        []byte
	timestamp   time.Time
	redelivered bool
}

var deliveryTagCounter atomic.Uint64

func nextDeliveryTag() uint64 {
	return deliveryTagCounter.Add(1)
}

func newMemoryMQ() *memoryMQ {
	return newMemoryMQWith(memoryQueueCapacity, 30*time.Second)
}

func newMemoryMQWith(capacity int, publishTimeout time.Duration) *memoryMQ {
	if capacity <= 0 {
		capacity = memoryQueueCapacity
	}
	if publishTimeout <= 0 {
		publishTimeout = 30 * time.Second
	}
	return &memoryMQ{
		queues:         make(map[string]*memoryQueue),
		closeChan:      make(chan struct{}),
		publishTimeout: publishTimeout,
		capacity:       capacity,
	}
}

// DeclareQueue 声明内存队列。同名再次声明直接成功，已有消息保留。
func (m *memoryMQ) DeclareQueue(queueName string, opt DeclareOptions) error {
	if queueName == "" {
		return fmt.Errorf("queue name is empty")
	}
	m.queuesMu.Lock()
	defer m.queuesMu.Unlock()
	if m.closed.Load() {
		return ErrClosed
	}
	if _, exists := m.queues[queueName]; exists {
		return nil
	}
	queue := &memoryQueue{
		name:       queueName,
		buf:        make([]*memoryMessage, 0, m.capacity),
		capacity:   m.capacity,
		consumers:  make(map[string]bool),
		durable:    opt.Durable,
		autoDelete: opt.AutoDelete,
		exclusive:  opt.Exclusive,
		created:    time.Now(),
	}
	queue.cond = sync.NewCond(&queue.mu)
	m.queues[queueName] = queue
	return nil
}

// GetQueue 返回当前排队数量和消费者数量。
func (m *memoryMQ) GetQueue(queueName string) (*Queue, error) {
	m.queuesMu.RLock()
	queue, exists := m.queues[queueName]
	closed := m.closed.Load()
	m.queuesMu.RUnlock()
	if closed {
		return nil, ErrClosed
	}
	if !exists {
		return nil, ErrQueueNotExists
	}
	queue.mu.Lock()
	defer queue.mu.Unlock()
	return &Queue{
		Name:      queue.name,
		Messages:  len(queue.buf),
		Consumers: len(queue.consumers),
	}, nil
}

// PublishSync 写入队列。缓冲区满时等待 ctx 结束。
func (m *memoryMQ) PublishSync(ctx context.Context, queueName string, body []byte) error {
	if queueName == "" {
		return fmt.Errorf("queue name is empty")
	}
	ctx, cancel := ensureDeadline(ctx, m.publishTimeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return publishWaitErr(ctx)
	}
	m.queuesMu.RLock()
	queue, exists := m.queues[queueName]
	closed := m.closed.Load()
	m.queuesMu.RUnlock()
	if closed {
		return ErrClosed
	}
	if !exists {
		return ErrQueueNotExists
	}
	msg := &memoryMessage{
		body:      cloneBody(body),
		timestamp: time.Now().UTC(),
	}
	return queue.publish(msg, ctx)
}

// PublishToExchange 在内存实现里把路由键当作队列名。没有路由键时使用交换机名。
func (m *memoryMQ) PublishToExchange(ctx context.Context, exchange, key string, body []byte) error {
	queueName := key
	if queueName == "" {
		queueName = exchange
	}
	if queueName == "" {
		return fmt.Errorf("exchange and routing key are empty")
	}
	return m.PublishSync(ctx, queueName, body)
}

// Consume 启动一个竞争消费者。确认行为由 ConsumeOptions.AutoAck 决定。
func (m *memoryMQ) Consume(queueName, consumer string, opt ConsumeOptions, handler func(*Delivery)) error {
	if queueName == "" {
		return fmt.Errorf("queue name is empty")
	}
	if handler == nil {
		return fmt.Errorf("handler is nil")
	}
	if consumer == "" {
		consumer = fmt.Sprintf("mq-consumer-%d", nextDeliveryTag())
	}

	m.queuesMu.Lock()
	if m.closed.Load() {
		m.queuesMu.Unlock()
		return ErrClosed
	}
	queue, exists := m.queues[queueName]
	if !exists {
		m.queuesMu.Unlock()
		return ErrQueueNotExists
	}
	if err := queue.addConsumer(consumer, opt.Exclusive); err != nil {
		m.queuesMu.Unlock()
		return err
	}
	m.consumerWG.Add(1)
	m.queuesMu.Unlock()

	ctx := opt.Context
	if ctx == nil {
		ctx = context.Background()
	}
	go m.consumeLoop(ctx, queue, consumer, opt.AutoAck, handler)
	return nil
}

func (q *memoryQueue) addConsumer(tag string, exclusive bool) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return ErrClosed
	}
	if _, exists := q.consumers[tag]; exists {
		return fmt.Errorf("%w: %s", ErrConsumerExists, tag)
	}
	if len(q.consumers) > 0 && (exclusive || q.exclusive) {
		return fmt.Errorf("queue %s already has a consumer", q.name)
	}
	for _, alreadyExclusive := range q.consumers {
		if alreadyExclusive {
			return fmt.Errorf("queue %s already has an exclusive consumer", q.name)
		}
	}
	q.consumers[tag] = exclusive
	return nil
}

func (m *memoryMQ) consumeLoop(ctx context.Context, queue *memoryQueue, consumer string, autoAck bool, handler func(*Delivery)) {
	defer m.consumerWG.Done()
	stop := context.AfterFunc(ctx, func() { queue.mu.Lock(); queue.cond.Broadcast(); queue.mu.Unlock() })
	defer stop()
	defer func() {
		queue.mu.Lock()
		delete(queue.consumers, consumer)
		queue.mu.Unlock()
	}()
	for {
		msg, err := queue.pop(ctx)
		if err != nil {
			return
		}
		delivery := newMemoryDelivery(queue, msg, consumer)
		if autoAck {
			_ = delivery.Ack(false)
		}
		invokeHandler(handler, delivery)
		if autoAck || delivery.acked() {
			continue
		}
		if err := delivery.Nack(false, !msg.redelivered); err != nil {
			return
		}
	}
}

func (q *memoryQueue) publish(msg *memoryMessage, ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return publishWaitErr(ctx)
	}
	stop := context.AfterFunc(ctx, func() { q.mu.Lock(); q.cond.Broadcast(); q.mu.Unlock() })
	defer stop()

	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.buf)+q.pending >= q.capacity && !q.closed {
		if err := ctx.Err(); err != nil {
			return publishWaitErr(ctx)
		}
		q.cond.Wait()
	}
	if q.closed {
		return ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return publishWaitErr(ctx)
	}
	q.buf = append(q.buf, msg)
	q.cond.Broadcast()
	return nil
}

func (q *memoryQueue) pop(ctx context.Context) (*memoryMessage, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.buf) == 0 && !q.closed && ctx.Err() == nil {
		q.cond.Wait()
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if q.closed {
		return nil, ErrClosed
	}
	msg := q.buf[0]
	q.buf[0] = nil
	q.buf = q.buf[1:]
	q.pending++
	return msg, nil
}

func (q *memoryQueue) settle(msg *memoryMessage, requeue bool) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.pending--
	defer q.cond.Broadcast()
	if !requeue {
		return nil
	}
	msg.redelivered = true
	if q.closed {
		return ErrClosed
	}
	q.buf = append([]*memoryMessage{msg}, q.buf...)
	q.cond.Broadcast()
	return nil
}

func (q *memoryQueue) shutdown() {
	q.mu.Lock()
	q.closed = true
	q.cond.Broadcast()
	q.mu.Unlock()
}

func newMemoryDelivery(queue *memoryQueue, msg *memoryMessage, consumer string) *Delivery {
	d := &Delivery{
		body:        msg.body,
		headers:     Table{},
		contentType: "application/json",
		consumerTag: consumer,
		deliveryTag: nextDeliveryTag(),
		redelivered: msg.redelivered,
		routingKey:  queue.name,
		timestamp:   msg.timestamp,
	}
	d.ackFn = func(bool) error { return queue.settle(msg, false) }
	d.nackFn = func(_, requeue bool) error { return queue.settle(msg, requeue) }
	d.rejectFn = func(requeue bool) error {
		return d.nackFn(false, requeue)
	}
	return d
}
