package logic

import (
	"context"
	"sync"
)

// ConnectionPool 通用连接池
type ConnectionPool struct {
	pool      chan Connection
	maxSize   int
	minSize   int
	mu        sync.RWMutex
	closed    bool
	factory   ConnectionFactory // 使用工厂接口替代具体创建函数
}

// NewConnectionPool 创建连接池
func NewConnectionPool(maxSize, minSize int, factory ConnectionFactory) *ConnectionPool {
	pool := &ConnectionPool{
		pool:    make(chan Connection, maxSize),
		maxSize: maxSize,
		minSize: minSize,
		factory: factory,
	}
	
	// 预创建最小连接数
	pool.preCreateConnections()
	
	return pool
}

// preCreateConnections 预创建连接
func (p *ConnectionPool) preCreateConnections() {
	for i := 0; i < p.minSize; i++ {
		if conn, err := p.factory.Create(); err == nil {
			p.pool <- conn
		}
	}
}

// Get 获取连接
func (p *ConnectionPool) Get() (Connection, error) {
	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()
		return nil, ErrPoolClosed
	}
	p.mu.RUnlock()
	
	select {
	case conn := <-p.pool:
		// 检查连接健康状态
		if conn.IsHealthy() {
			return conn, nil
		}
		// 连接不健康，关闭并创建新连接
		conn.Close()
		return p.createNewConnection()
	default:
		// 池中没有可用连接，创建新连接
		return p.createNewConnection()
	}
}

// Put 归还连接
func (p *ConnectionPool) Put(conn Connection) {
	if conn == nil {
		return
	}
	
	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()
		conn.Close()
		return
	}
	p.mu.RUnlock()
	
	// 检查连接健康状态
	if !conn.IsHealthy() {
		conn.Close()
		return
	}
	
	select {
	case p.pool <- conn:
		// 成功归还
	default:
		// 池已满，关闭连接
		conn.Close()
	}
}

// createNewConnection 创建新连接
func (p *ConnectionPool) createNewConnection() (Connection, error) {
	return p.factory.Create()
}

// Close 关闭连接池
func (p *ConnectionPool) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	if p.closed {
		return nil
	}
	
	p.closed = true
	close(p.pool)
	
	// 关闭所有连接
	for conn := range p.pool {
		conn.Close()
	}
	
	return nil
}

// HealthCheck 健康检查
func (p *ConnectionPool) HealthCheck() error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	
	if p.closed {
		return ErrPoolClosed
	}
	
	// 检查池中连接数量
	if len(p.pool) < p.minSize {
		util.FieldLog(context.Background()).Warnf("connection pool size below minimum: %d/%d", len(p.pool), p.minSize)
	}
	
	return nil
}

// Stats 获取连接池统计信息
func (p *ConnectionPool) Stats() map[string]interface{} {
	p.mu.RLock()
	defer p.mu.RUnlock()
	
	return map[string]interface{}{
		"current_size": len(p.pool),
		"max_size":     p.maxSize,
		"min_size":     p.minSize,
		"closed":       p.closed,
	}
}
