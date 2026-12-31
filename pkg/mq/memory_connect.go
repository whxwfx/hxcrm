package mq

import (
	"context"
)

// WaitForConnection 内存实现没有外部连接。ctx 已结束或队列已关闭时返回错误。
func (m *memoryMQ) WaitForConnection(ctx context.Context) error {
	if m.closed.Load() {
		return ErrClosed
	}
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	return nil
}

// HealthCheck 返回内存队列的健康快照。
func (m *memoryMQ) HealthCheck() HealthCheckResult {
	m.queuesMu.RLock()
	defer m.queuesMu.RUnlock()
	closed := m.closed.Load()
	available := 0
	if !closed {
		available = 1
	}
	return HealthCheckResult{
		TotalConnections:     1,
		AvailableConnections: available,
		Queues:               len(m.queues),
		Closed:               closed,
		Connections: []Connection{
			{
				URL:       "memory://localhost",
				Available: !closed,
			},
		},
	}
}

// Close 唤醒阻塞中的发布和消费，并等待消费循环退出。
func (m *memoryMQ) Close() {
	m.closeOnce.Do(func() {
		m.queuesMu.Lock()
		m.closed.Store(true)
		close(m.closeChan)
		queues := make([]*memoryQueue, 0, len(m.queues))
		for _, queue := range m.queues {
			queues = append(queues, queue)
		}
		m.queuesMu.Unlock()
		for _, queue := range queues {
			queue.shutdown()
		}
	})
	m.consumerWG.Wait()
}
