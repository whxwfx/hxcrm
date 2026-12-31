package mq

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func (mq *rabbitMQ) initConnectionPool() {
	mq.connections = make([]*connection, mq.cfg.PoolSize)
	for i := 0; i < mq.cfg.PoolSize; i++ {
		conn := &connection{
			url:   mq.cfg.URL,
			index: i,
		}
		mq.connections[i] = conn
		mq.serveWG.Add(1)
		go mq.serve(conn)
	}
}

// serve 维持一条连接：连上之后盯住连接和发布通道，断开就退避重连，直到客户端关闭。
func (mq *rabbitMQ) serve(conn *connection) {
	defer mq.serveWG.Done()
	attempt := 0
	for {
		// 客户端关闭时不在这里拆连接：在途消息还要靠它确认，统一由 Close 在消费排空后关闭。
		if mq.closed.Load() {
			return
		}
		err := conn.connect(mq)
		if err != nil {
			if mq.closed.Load() {
				return
			}
			attempt++
			if attempt == 1 || (mq.cfg.MaxRetries > 0 && attempt%mq.cfg.MaxRetries == 0) {
				log.Printf("rabbitmq connection[%d] to %s unavailable (attempt %d): %v", conn.index, redactURL(conn.url), attempt, err)
			}
			if !mq.wait(backoffDelay(attempt, mq.cfg.ReconnectDelay, mq.cfg.MaxRetries)) {
				return
			}
			continue
		}
		if attempt > 0 {
			log.Printf("rabbitmq connection[%d] to %s restored", conn.index, redactURL(conn.url))
		} else {
			log.Printf("rabbitmq connection[%d] established to %s", conn.index, redactURL(conn.url))
		}
		attempt = 0
		lost := mq.watch(conn)
		if mq.closed.Load() {
			return
		}
		conn.shutdownConn()
		if !lost {
			continue
		}
		attempt++
		if !mq.wait(backoffDelay(attempt, mq.cfg.ReconnectDelay, mq.cfg.MaxRetries)) {
			return
		}
	}
}

// watch 盯住连接和发布通道。连接断开或发布通道无法恢复时返回 true。
func (mq *rabbitMQ) watch(conn *connection) bool {
	for {
		if mq.closed.Load() {
			return false
		}
		connClose, chClose := conn.watches()
		if connClose == nil {
			return true
		}
		select {
		case <-mq.closeChan:
			return false
		case err := <-connClose:
			logClose("connection", conn.index, err)
			return true
		case err := <-chClose:
			logClose("publish channel", conn.index, err)
			if mq.closed.Load() {
				return false
			}
			if err := conn.reopenPublish(mq); err != nil {
				log.Printf("rabbitmq connection[%d] publish channel reopen failed: %v", conn.index, err)
				return true
			}
			log.Printf("rabbitmq connection[%d] publish channel restored", conn.index)
		}
	}
}

func logClose(kind string, index int, err *amqp.Error) {
	if err != nil {
		log.Printf("rabbitmq %s[%d] closed: %v", kind, index, err)
		return
	}
	log.Printf("rabbitmq %s[%d] closed", kind, index)
}

func (mq *rabbitMQ) wait(delay time.Duration) bool {
	return mq.waitConsumer(context.Background(), delay)
}
func (mq *rabbitMQ) waitConsumer(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-mq.closeChan:
		return false
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// WaitForConnection 等待至少一条发布连接可用，或 ctx 结束。
func (mq *rabbitMQ) WaitForConnection(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		if mq.closed.Load() {
			return ErrClosed
		}
		if err := ctx.Err(); err != nil {
			return waitConnErr(ctx)
		}
		if _, err := mq.pickConnection(); err == nil {
			return nil
		}
		select {
		case <-mq.closeChan:
			return ErrClosed
		case <-ctx.Done():
			return waitConnErr(ctx)
		case <-ticker.C:
		}
	}
}

func waitConnErr(ctx context.Context) error {
	err := ctx.Err()
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("timeout waiting for connection: %w", err)
	}
	return err
}

// HealthCheck 返回连接池快照。地址中的密码已遮盖。
func (mq *rabbitMQ) HealthCheck() HealthCheckResult {
	mq.connMu.RLock()
	result := HealthCheckResult{
		TotalConnections: len(mq.connections),
		Closed:           mq.closed.Load(),
		Connections:      make([]Connection, len(mq.connections)),
	}
	available := 0
	for i, conn := range mq.connections {
		conn.mu.Lock()
		result.Connections[i] = Connection{
			URL:       redactURL(conn.url),
			Available: conn.available,
		}
		if conn.available {
			available++
		}
		conn.mu.Unlock()
	}
	mq.connMu.RUnlock()

	mq.queueMu.RLock()
	result.Queues = len(mq.queues)
	mq.queueMu.RUnlock()
	result.AvailableConnections = available
	return result
}

// Close 停止重连并关闭全部连接。可以重复调用。
// 顺序是先停掉新投递，等消费循环把在途消息处理完，最后才关闭连接。
func (mq *rabbitMQ) Close() {
	mq.closeOnce.Do(func() {
		mq.consumerMu.Lock()
		mq.closed.Store(true)
		mq.consumerMu.Unlock()
		close(mq.closeChan)
	})
	mq.consumerWG.Wait()
	mq.connMu.RLock()
	conns := append([]*connection(nil), mq.connections...)
	mq.connMu.RUnlock()
	shutdown := mq.shutdown
	if shutdown == nil {
		shutdown = func(conn *connection) { conn.shutdownConn() }
	}
	for _, conn := range conns {
		shutdown(conn)
	}
	mq.serveWG.Wait()
	log.Println("All RabbitMQ connections closed.")
}

func (mq *rabbitMQ) pickConnection() (*connection, error) {
	mq.connMu.RLock()
	defer mq.connMu.RUnlock()
	if mq.closed.Load() {
		return nil, ErrClosed
	}
	n := len(mq.connections)
	if n == 0 {
		return nil, ErrNoAvailableConnection
	}
	start := int(mq.rr.Add(1))
	for i := 0; i < n; i++ {
		conn := mq.connections[(start+i)%n]
		conn.mu.Lock()
		ready := conn.available && conn.pubCh != nil && conn.amqpConn != nil
		conn.mu.Unlock()
		if ready {
			return conn, nil
		}
	}
	return nil, ErrNoAvailableConnection
}

func (mq *rabbitMQ) connectionByIndex(index int) (*connection, error) {
	mq.connMu.RLock()
	defer mq.connMu.RUnlock()
	if mq.closed.Load() {
		return nil, ErrClosed
	}
	if index < 0 || index >= len(mq.connections) {
		return nil, ErrNoAvailableConnection
	}
	conn := mq.connections[index]
	conn.mu.Lock()
	ready := conn.available && conn.amqpConn != nil
	conn.mu.Unlock()
	if !ready {
		return nil, ErrNoAvailableConnection
	}
	return conn, nil
}
