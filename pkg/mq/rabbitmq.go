package mq

import (
	"context"
	"fmt"
	"log"
	"sync"
	"sync/atomic"

	amqp "github.com/rabbitmq/amqp091-go"
)

// rabbitMQ 管理连接池、队列拓扑和消费者。
type rabbitMQ struct {
	cfg Config

	connMu      sync.RWMutex
	connections []*connection
	rr          atomic.Uint32
	// serveWG 是连接维护循环，consumerWG 是消费循环。分开等待，关闭时才能先排空在途消息再关连接。
	serveWG    sync.WaitGroup
	consumerWG sync.WaitGroup
	// shutdown 关闭一条池连接，为空时使用连接自身的关闭。
	shutdown func(*connection)

	queueMu sync.RWMutex
	queues  map[string]queueDecl

	consumerMu  sync.Mutex
	consumers   map[string]struct{}
	consumerSeq atomic.Uint64

	closed    atomic.Bool
	closeOnce sync.Once
	closeChan chan struct{}
}

func newRabbitMQ(config *Config) (*rabbitMQ, error) {
	if config == nil {
		return nil, fmt.Errorf("config is nil")
	}
	if config.PoolSize <= 0 {
		return nil, fmt.Errorf("pool size is less than 0")
	}
	if config.URL == "" {
		return nil, fmt.Errorf("url is empty")
	}
	mq := &rabbitMQ{
		cfg:       *config,
		queues:    make(map[string]queueDecl),
		consumers: make(map[string]struct{}),
		closeChan: make(chan struct{}),
	}
	mq.initConnectionPool()
	return mq, nil
}

// DeclareQueue 声明队列，并把参数记下来，供断线后重新声明。
func (mq *rabbitMQ) DeclareQueue(queueName string, opt DeclareOptions) error {
	if queueName == "" {
		return fmt.Errorf("queue name is empty")
	}
	if mq.closed.Load() {
		return ErrClosed
	}
	conn, err := mq.pickConnection()
	if err != nil {
		return err
	}
	decl := queueDecl{
		name:       queueName,
		durable:    opt.Durable,
		autoDelete: opt.AutoDelete,
		exclusive:  opt.Exclusive,
		noWait:     opt.NoWait,
		args:       copyTable(opt.Args),
		owner:      -1,
	}
	if opt.Exclusive {
		decl.owner = conn.index
	}
	err = conn.withEphemeral(func(ch *amqp.Channel) error {
		_, err := ch.QueueDeclare(queueName, opt.Durable, opt.AutoDelete, opt.Exclusive, opt.NoWait, tableToAmqp(decl.args))
		return err
	})
	if err != nil {
		return err
	}
	mq.queueMu.Lock()
	mq.queues[queueName] = decl
	mq.queueMu.Unlock()
	return nil
}

// GetQueue 通过临时通道查看队列深度，避免把发布通道暴露给可能关闭通道的 RPC。
func (mq *rabbitMQ) GetQueue(queueName string) (*Queue, error) {
	decl, ok := mq.queue(queueName)
	if !ok {
		return nil, ErrQueueNotExists
	}
	conn, err := mq.connectionForQueue(queueName)
	if err != nil {
		return nil, err
	}
	var info *Queue
	err = conn.withEphemeral(func(ch *amqp.Channel) error {
		q, err := ch.QueueDeclarePassive(queueName, decl.durable, decl.autoDelete, decl.exclusive, false, tableToAmqp(decl.args))
		if err != nil {
			return err
		}
		info = queueFromAMQP(q)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return info, nil
}

// PublishSync 把消息发到默认交换机，路由键为队列名，并等待这条消息自己的 confirm。
func (mq *rabbitMQ) PublishSync(ctx context.Context, queueName string, body []byte) error {
	if queueName == "" {
		return fmt.Errorf("queue name is empty")
	}
	return mq.publish(ctx, "", queueName, body)
}

// PublishToExchange 把消息发到指定交换机并等待 confirm。mandatory 打开，路由失败会返回 ErrUnroutable。
func (mq *rabbitMQ) PublishToExchange(ctx context.Context, exchange, key string, body []byte) error {
	if exchange == "" && key == "" {
		return fmt.Errorf("exchange and routing key are empty")
	}
	return mq.publish(ctx, exchange, key, body)
}

func (mq *rabbitMQ) publish(ctx context.Context, exchange, key string, body []byte) error {
	if mq.closed.Load() {
		return ErrClosed
	}
	ctx, cancel := ensureDeadline(ctx, mq.cfg.PublishTimeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return publishWaitErr(ctx)
	}
	conn, err := mq.connectionForPublish(exchange, key)
	if err != nil {
		return err
	}

	conn.publishMu.Lock()
	defer conn.publishMu.Unlock()

	conn.mu.Lock()
	ch := conn.pubCh
	returns := conn.returns
	ready := conn.available && ch != nil && returns != nil
	conn.mu.Unlock()
	if !ready {
		return ErrNoAvailableConnection
	}

	dc, err := ch.PublishWithDeferredConfirm(exchange, key, true, false, publishProperties(body))
	if err != nil {
		conn.retirePublishChannel()
		return err
	}
	if dc == nil {
		conn.retirePublishChannel()
		return fmt.Errorf("publisher confirms are not enabled")
	}

	select {
	case <-dc.Done():
		if !dc.Acked() {
			if ch.IsClosed() {
				conn.markPublishDown()
			}
			return ErrPublishNack
		}
		select {
		case ret, ok := <-returns:
			if !ok {
				conn.markPublishDown()
				return ErrNoAvailableConnection
			}
			return unroutableError(ret)
		default:
			return nil
		}
	case ret, ok := <-returns:
		if !ok {
			conn.markPublishDown()
			return ErrNoAvailableConnection
		}
		select {
		case <-dc.Done():
		case <-ctx.Done():
			conn.retirePublishChannel()
			return publishWaitErr(ctx)
		case <-mq.closeChan:
			return ErrClosed
		}
		return unroutableError(ret)
	case <-ctx.Done():
		// 截止后这条 confirm 还可能晚到。关掉发布通道，避免下一条消息读到过期的 return。
		conn.retirePublishChannel()
		return publishWaitErr(ctx)
	case <-mq.closeChan:
		return ErrClosed
	}
}

func (c *connection) markPublishDown() {
	c.mu.Lock()
	c.available = false
	c.pubCh = nil
	c.returns = nil
	c.mu.Unlock()
}

// Consume 注册消费者。确认规则见 MessageQueue。通道断开后会重新声明队列并继续消费，直到 Close。
func (mq *rabbitMQ) Consume(queueName, consumer string, opt ConsumeOptions, handler func(*Delivery)) error {
	if queueName == "" {
		return fmt.Errorf("queue name is empty")
	}
	if handler == nil {
		return fmt.Errorf("handler is nil")
	}
	if mq.closed.Load() {
		return ErrClosed
	}
	if consumer == "" {
		consumer = fmt.Sprintf("mq-consumer-%d", mq.consumerSeq.Add(1))
	}
	if opt.Context == nil {
		opt.Context = context.Background()
	}
	spec := consumeSpec{ctx: opt.Context,
		id:        queueName + "\x00" + consumer,
		queue:     queueName,
		consumer:  consumer,
		autoAck:   opt.AutoAck,
		exclusive: opt.Exclusive,
		noLocal:   opt.NoLocal,
		noWait:    opt.NoWait,
		args:      copyTable(opt.Args),
		handler:   handler,
	}

	session, err := mq.openConsumer(spec)
	if err != nil {
		return err
	}
	mq.consumerMu.Lock()
	if mq.closed.Load() {
		mq.consumerMu.Unlock()
		session.close()
		return ErrClosed
	}
	if _, exists := mq.consumers[spec.id]; exists {
		mq.consumerMu.Unlock()
		session.close()
		return fmt.Errorf("%w: %s", ErrConsumerExists, consumer)
	}
	mq.consumers[spec.id] = struct{}{}
	mq.consumerWG.Add(1)
	mq.consumerMu.Unlock()

	go mq.consumeLoop(spec, session)
	return nil
}

type consumeSpec struct {
	ctx       context.Context
	id        string
	queue     string
	consumer  string
	autoAck   bool
	exclusive bool
	noLocal   bool
	noWait    bool
	args      Table
	handler   func(*Delivery)
}

type consumerSession struct {
	ch   *amqp.Channel
	msgs <-chan amqp.Delivery
}

func (s *consumerSession) close() {
	if s == nil || s.ch == nil {
		return
	}
	_ = s.ch.Close()
	s.ch = nil
}

func (mq *rabbitMQ) consumeLoop(spec consumeSpec, session *consumerSession) {
	defer mq.consumerWG.Done()
	defer func() {
		mq.consumerMu.Lock()
		delete(mq.consumers, spec.id)
		mq.consumerMu.Unlock()
	}()

	delay := mq.cfg.ReconnectDelay
	if delay <= 0 {
		delay = defaultConfig.ReconnectDelay
	}
	for {
		err := mq.pump(spec, session)
		session.close()
		if mq.closed.Load() || spec.ctx.Err() != nil {
			return
		}
		log.Printf("mq consumer %s on queue %s interrupted: %v", spec.consumer, spec.queue, err)
		for {
			if !mq.waitConsumer(spec.ctx, delay) || mq.closed.Load() {
				return
			}
			next, openErr := mq.openConsumer(spec)
			if openErr == nil {
				session = next
				delay = mq.cfg.ReconnectDelay
				if delay <= 0 {
					delay = defaultConfig.ReconnectDelay
				}
				log.Printf("mq consumer %s on queue %s restored", spec.consumer, spec.queue)
				break
			}
			log.Printf("mq consumer %s on queue %s reopen failed: %v", spec.consumer, spec.queue, openErr)
			if delay < maxReconnectDelay {
				delay *= 2
				if delay > maxReconnectDelay {
					delay = maxReconnectDelay
				}
			}
		}
	}
}

func (mq *rabbitMQ) pump(spec consumeSpec, session *consumerSession) error {
	if session == nil || session.msgs == nil {
		return ErrNoAvailableConnection
	}
	for {
		select {
		case <-mq.closeChan:
			return ErrClosed
		case <-spec.ctx.Done():
			return spec.ctx.Err()
		case msg, ok := <-session.msgs:
			if !ok {
				return fmt.Errorf("delivery channel closed")
			}
			delivery := newAMQPDelivery(msg, spec.autoAck)
			invokeHandler(spec.handler, delivery)
			if spec.autoAck || delivery.acked() {
				continue
			}
			// 处理函数没确认时不能一直占着 prefetch。第一次重新入队，再次丢弃。
			_ = delivery.Nack(false, !delivery.Redelivered())
		}
	}
}

func (mq *rabbitMQ) openConsumer(spec consumeSpec) (*consumerSession, error) {
	conn, err := mq.connectionForQueue(spec.queue)
	if err != nil {
		return nil, err
	}
	conn.mu.Lock()
	amqpConn := conn.amqpConn
	conn.mu.Unlock()
	if amqpConn == nil || amqpConn.IsClosed() {
		return nil, ErrNoAvailableConnection
	}
	ch, err := amqpConn.Channel()
	if err != nil {
		return nil, err
	}
	if err := ch.Qos(mq.cfg.Prefetch, 0, false); err != nil {
		_ = ch.Close()
		return nil, err
	}
	if err := mq.declareQueueOn(ch, spec.queue); err != nil {
		_ = ch.Close()
		return nil, err
	}
	msgs, err := ch.Consume(spec.queue, spec.consumer, spec.autoAck, spec.exclusive, spec.noLocal, spec.noWait, tableToAmqp(spec.args))
	if err != nil {
		_ = ch.Close()
		return nil, err
	}
	return &consumerSession{ch: ch, msgs: msgs}, nil
}

func (mq *rabbitMQ) declareQueueOn(ch *amqp.Channel, name string) error {
	decl, ok := mq.queue(name)
	if !ok {
		return nil
	}
	_, err := ch.QueueDeclare(decl.name, decl.durable, decl.autoDelete, decl.exclusive, decl.noWait, tableToAmqp(decl.args))
	return err
}

func (mq *rabbitMQ) redeclareAll(connIndex int, ch *amqp.Channel) error {
	mq.queueMu.RLock()
	decls := make([]queueDecl, 0, len(mq.queues))
	for _, decl := range mq.queues {
		decls = append(decls, decl)
	}
	mq.queueMu.RUnlock()
	for _, decl := range decls {
		if decl.exclusive && decl.owner != connIndex {
			continue
		}
		if _, err := ch.QueueDeclare(decl.name, decl.durable, decl.autoDelete, decl.exclusive, decl.noWait, tableToAmqp(decl.args)); err != nil {
			return fmt.Errorf("redeclare queue %s: %w", decl.name, err)
		}
	}
	return nil
}

func (mq *rabbitMQ) queue(name string) (queueDecl, bool) {
	mq.queueMu.RLock()
	defer mq.queueMu.RUnlock()
	decl, ok := mq.queues[name]
	return decl, ok
}

func (mq *rabbitMQ) connectionForQueue(name string) (*connection, error) {
	decl, ok := mq.queue(name)
	if ok && decl.exclusive {
		return mq.connectionByIndex(decl.owner)
	}
	return mq.pickConnection()
}

func (mq *rabbitMQ) connectionForPublish(exchange, key string) (*connection, error) {
	if exchange == "" {
		return mq.connectionForQueue(key)
	}
	if decl, ok := mq.queue(key); ok && decl.exclusive {
		return mq.connectionByIndex(decl.owner)
	}
	return mq.pickConnection()
}
