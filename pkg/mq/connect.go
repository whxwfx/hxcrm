package mq

import (
	"fmt"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
)

// connection 是池里的一条 TCP 连接。发布通道与消费通道分开，发布通道同一时刻只服务一条未确认消息。
type connection struct {
	url   string
	index int

	mu        sync.Mutex
	publishMu sync.Mutex

	amqpConn    *amqp.Connection
	pubCh       *amqp.Channel
	returns     chan amqp.Return
	notifyClose chan *amqp.Error
	chanClose   chan *amqp.Error
	available   bool
}

func (c *connection) connect(parent *rabbitMQ) error {
	if parent.closed.Load() {
		return ErrClosed
	}
	props := amqp.NewConnectionProperties()
	props["connection_name"] = fmt.Sprintf("hxgoai-mq-%d", c.index)
	amqpConn, err := amqp.DialConfig(c.url, amqp.Config{
		Heartbeat:  defaultHeartbeat,
		Locale:     "en_US",
		Dial:       amqp.DefaultDial(min(defaultDialTimeout, parent.cfg.ConnectTimeout)),
		Properties: props,
	})
	if err != nil {
		return err
	}
	if parent.closed.Load() {
		_ = amqpConn.Close()
		return ErrClosed
	}

	c.mu.Lock()
	c.amqpConn = amqpConn
	c.notifyClose = amqpConn.NotifyClose(make(chan *amqp.Error, 1))
	c.mu.Unlock()

	if err := c.reopenPublish(parent); err != nil {
		// 关闭途中拨号成功的连接留给 Close 统一回收，避免先于在途消息的确认拆掉连接。
		if !parent.closed.Load() {
			c.shutdownConn()
		}
		return err
	}
	return nil
}

// reopenPublish 打开一条 confirm 通道并重新声明拓扑。调用方不得持有 publishMu。
func (c *connection) reopenPublish(parent *rabbitMQ) error {
	c.publishMu.Lock()
	defer c.publishMu.Unlock()

	c.mu.Lock()
	amqpConn := c.amqpConn
	c.available = false
	c.mu.Unlock()
	if amqpConn == nil || amqpConn.IsClosed() {
		return ErrNoAvailableConnection
	}

	ch, err := amqpConn.Channel()
	if err != nil {
		return err
	}
	if err := ch.Confirm(false); err != nil {
		_ = ch.Close()
		return err
	}
	returns := ch.NotifyReturn(make(chan amqp.Return, 1))
	chClose := ch.NotifyClose(make(chan *amqp.Error, 1))
	if err := parent.redeclareAll(c.index, ch); err != nil {
		_ = ch.Close()
		return err
	}
	if parent.closed.Load() {
		_ = ch.Close()
		return ErrClosed
	}

	c.mu.Lock()
	old := c.pubCh
	c.pubCh = ch
	c.returns = returns
	c.chanClose = chClose
	c.available = true
	c.mu.Unlock()
	if old != nil && old != ch {
		_ = old.Close()
	}
	return nil
}

// retirePublishChannel 丢掉当前发布通道，让监听循环另开一条。调用方必须持有 publishMu。
// 关闭放到别的 goroutine 里，并先排空 return，避免代理把 basic.return 写进无人接收的通道时卡住连接读循环。
func (c *connection) retirePublishChannel() {
	c.mu.Lock()
	ch := c.pubCh
	returns := c.returns
	c.pubCh = nil
	c.returns = nil
	c.available = false
	c.mu.Unlock()
	if ch == nil {
		return
	}
	if returns != nil {
		go func() {
			for range returns {
			}
		}()
	}
	go func() {
		_ = ch.Close()
	}()
}

func (c *connection) shutdownConn() {
	c.publishMu.Lock()
	c.mu.Lock()
	ch := c.pubCh
	amqpConn := c.amqpConn
	c.pubCh = nil
	c.amqpConn = nil
	c.returns = nil
	c.chanClose = nil
	c.notifyClose = nil
	c.available = false
	c.mu.Unlock()
	c.publishMu.Unlock()
	if ch != nil {
		_ = ch.Close()
	}
	if amqpConn != nil {
		_ = amqpConn.Close()
	}
}

func (c *connection) watches() (<-chan *amqp.Error, <-chan *amqp.Error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.notifyClose, c.chanClose
}

// withEphemeral 在一条临时通道上做拓扑操作，避免声明失败把发布通道一起关掉。
func (c *connection) withEphemeral(fn func(*amqp.Channel) error) error {
	c.mu.Lock()
	amqpConn := c.amqpConn
	ready := c.available && amqpConn != nil
	c.mu.Unlock()
	if !ready || amqpConn.IsClosed() {
		return ErrNoAvailableConnection
	}
	ch, err := amqpConn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()
	return fn(ch)
}
