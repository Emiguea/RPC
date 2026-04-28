package pool

import (
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/rpc-framework/protocol"
	"github.com/rpc-framework/transport"
)

type PooledConn struct {
	conn       io.ReadWriteCloser
	addr       string
	protocol   string
	createdAt  time.Time
	lastUsedAt time.Time
	inUse      bool
	closed     bool
}

type ConnectionPool struct {
	addr        string
	protocol    string
	maxIdle     int
	maxActive   int
	idleTimeout time.Duration
	dialTimeout time.Duration

	idleConns   []*PooledConn
	activeConns map[*PooledConn]bool
	mu          sync.Mutex

	waitCount   int64
	waitTime    time.Duration
	hitsCount   int64
	missesCount int64

	heartbeatInterval time.Duration
	heartbeatStop     chan struct{}
}

type PoolConfig struct {
	MaxIdle           int
	MaxActive         int
	IdleTimeout       time.Duration
	DialTimeout       time.Duration
	HeartbeatInterval time.Duration
}

var DefaultPoolConfig = &PoolConfig{
	MaxIdle:           10,
	MaxActive:         100,
	IdleTimeout:       5 * time.Minute,
	DialTimeout:       5 * time.Second,
	HeartbeatInterval: 30 * time.Second,
}

func NewConnectionPool(addr, protocol string, config *PoolConfig) *ConnectionPool {
	if config == nil {
		config = DefaultPoolConfig
	}

	pool := &ConnectionPool{
		addr:              addr,
		protocol:          protocol,
		maxIdle:           config.MaxIdle,
		maxActive:         config.MaxActive,
		idleTimeout:       config.IdleTimeout,
		dialTimeout:       config.DialTimeout,
		heartbeatInterval: config.HeartbeatInterval,
		idleConns:         make([]*PooledConn, 0),
		activeConns:       make(map[*PooledConn]bool),
		heartbeatStop:     make(chan struct{}),
	}

	if pool.heartbeatInterval > 0 {
		go pool.heartbeatLoop()
	}

	go pool.idleCleanupLoop()

	return pool
}

func (p *ConnectionPool) Get() (*PooledConn, error) {
	p.mu.Lock()

	for i := len(p.idleConns) - 1; i >= 0; i-- {
		conn := p.idleConns[i]
		if time.Since(conn.lastUsedAt) > p.idleTimeout {
			p.idleConns = append(p.idleConns[:i], p.idleConns[i+1:]...)
			conn.closed = true
			conn.conn.Close()
			continue
		}

		p.idleConns = append(p.idleConns[:i], p.idleConns[i+1:]...)
		conn.inUse = true
		conn.lastUsedAt = time.Now()
		p.activeConns[conn] = true
		p.hitsCount++
		p.mu.Unlock()
		return conn, nil
	}

	p.missesCount++

	if p.maxActive > 0 && len(p.activeConns) >= p.maxActive {
		p.mu.Unlock()
		return nil, ErrPoolExhausted
	}

	p.mu.Unlock()

	conn, err := p.dial()
	if err != nil {
		return nil, err
	}

	p.mu.Lock()
	conn.inUse = true
	p.activeConns[conn] = true
	p.mu.Unlock()

	return conn, nil
}

func (p *ConnectionPool) Put(conn *PooledConn) error {
	if conn == nil {
		return nil
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.activeConns[conn] {
		return nil
	}

	delete(p.activeConns, conn)
	conn.inUse = false
	conn.lastUsedAt = time.Now()

	if p.maxIdle > 0 && len(p.idleConns) < p.maxIdle {
		p.idleConns = append(p.idleConns, conn)
	} else {
		conn.closed = true
		conn.conn.Close()
	}

	return nil
}

func (p *ConnectionPool) Close(conn *PooledConn) error {
	if conn == nil {
		return nil
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	delete(p.activeConns, conn)
	conn.closed = true
	return conn.conn.Close()
}

func (p *ConnectionPool) dial() (*PooledConn, error) {
	tm := transport.DefaultTransportManager()
	t, ok := tm.Get(p.protocol)
	if !ok {
		return nil, transport.ErrUnsupportedProtocol
	}

	conn, err := t.Dial(p.addr, p.dialTimeout)
	if err != nil {
		return nil, err
	}

	return &PooledConn{
		conn:       conn,
		addr:       p.addr,
		protocol:   p.protocol,
		createdAt:  time.Now(),
		lastUsedAt: time.Now(),
		inUse:      false,
		closed:     false,
	}, nil
}

func (p *ConnectionPool) idleCleanupLoop() {
	ticker := time.NewTicker(p.idleTimeout / 2)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			p.cleanupIdle()
		case <-p.heartbeatStop:
			return
		}
	}
}

func (p *ConnectionPool) cleanupIdle() {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := time.Now()
	newIdle := make([]*PooledConn, 0, len(p.idleConns))

	for _, conn := range p.idleConns {
		if now.Sub(conn.lastUsedAt) > p.idleTimeout {
			conn.closed = true
			conn.conn.Close()
		} else {
			newIdle = append(newIdle, conn)
		}
	}

	p.idleConns = newIdle
}

func (p *ConnectionPool) heartbeatLoop() {
	if p.heartbeatInterval <= 0 {
		return
	}

	ticker := time.NewTicker(p.heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			p.sendHeartbeats()
		case <-p.heartbeatStop:
			return
		}
	}
}

func (p *ConnectionPool) sendHeartbeats() {
	p.mu.Lock()
	conns := make([]*PooledConn, 0, len(p.idleConns))
	for _, conn := range p.idleConns {
		if !conn.closed {
			conns = append(conns, conn)
		}
	}
	p.mu.Unlock()

	for _, conn := range conns {
		if err := p.sendHeartbeat(conn); err != nil {
			p.mu.Lock()
			for i, c := range p.idleConns {
				if c == conn {
					p.idleConns = append(p.idleConns[:i], p.idleConns[i+1:]...)
					break
				}
			}
			conn.closed = true
			conn.conn.Close()
			p.mu.Unlock()
		}
	}
}

func (p *ConnectionPool) sendHeartbeat(conn *PooledConn) error {
	header := protocol.NewHeartbeatHeader(0)
	frame := protocol.NewFrame(header, nil)

	_, err := conn.conn.Write(frame.Encode())
	if err != nil {
		return err
	}

	return nil
}

func (p *ConnectionPool) Stats() PoolStats {
	p.mu.Lock()
	defer p.mu.Unlock()

	return PoolStats{
		IdleConns:   len(p.idleConns),
		ActiveConns: len(p.activeConns),
		WaitCount:   p.waitCount,
		WaitTime:    p.waitTime,
		Hits:        p.hitsCount,
		Misses:      p.missesCount,
	}
}

type PoolStats struct {
	IdleConns   int
	ActiveConns int
	WaitCount   int64
	WaitTime    time.Duration
	Hits        int64
	Misses      int64
}

func (p *ConnectionPool) Shutdown() {
	close(p.heartbeatStop)

	p.mu.Lock()
	defer p.mu.Unlock()

	for _, conn := range p.idleConns {
		conn.closed = true
		conn.conn.Close()
	}
	p.idleConns = nil

	for conn := range p.activeConns {
		conn.closed = true
		conn.conn.Close()
	}
	p.activeConns = make(map[*PooledConn]bool)
}

type PoolManager struct {
	pools map[string]*ConnectionPool
	mu    sync.RWMutex
	config *PoolConfig
}

func NewPoolManager(config *PoolConfig) *PoolManager {
	if config == nil {
		config = DefaultPoolConfig
	}
	return &PoolManager{
		pools:  make(map[string]*ConnectionPool),
		config: config,
	}
}

func (m *PoolManager) GetPool(addr, protocol string) *ConnectionPool {
	key := fmt.Sprintf("%s:%s", protocol, addr)

	m.mu.RLock()
	if pool, ok := m.pools[key]; ok {
		m.mu.RUnlock()
		return pool
	}
	m.mu.RUnlock()

	m.mu.Lock()
	defer m.mu.Unlock()

	if pool, ok := m.pools[key]; ok {
		return pool
	}

	pool := NewConnectionPool(addr, protocol, m.config)
	m.pools[key] = pool
	return pool
}

func (m *PoolManager) Shutdown() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, pool := range m.pools {
		pool.Shutdown()
	}
	m.pools = make(map[string]*ConnectionPool)
}

func (c *PooledConn) Read(p []byte) (n int, err error) {
	if c.closed {
		return 0, io.EOF
	}
	return c.conn.Read(p)
}

func (c *PooledConn) Write(p []byte) (n int, err error) {
	if c.closed {
		return 0, io.EOF
	}
	return c.conn.Write(p)
}

func (c *PooledConn) Close() error {
	if c.closed {
		return nil
	}
	return c.conn.Close()
}

type PooledClient struct {
	conn    *PooledConn
	pool    *ConnectionPool
	codec   protocol.Codec
	seq     uint32
	mu      sync.Mutex
	pending map[uint32]*poolCall
}

type poolCall struct {
	ServiceMethod string
	Args          interface{}
	Reply         interface{}
	Error         error
	Done          chan *poolCall
	seq           uint32
}

func NewPooledClient(pool *ConnectionPool) (*PooledClient, error) {
	conn, err := pool.Get()
	if err != nil {
		return nil, err
	}

	client := &PooledClient{
		conn:    conn,
		pool:    pool,
		codec:   protocol.NewGobCodec(),
		pending: make(map[uint32]*poolCall),
	}

	go client.input()
	return client, nil
}

func (c *PooledClient) input() {
	decoder := protocol.NewFrameDecoder(c.conn)

	for {
		frame, err := decoder.ReadFrame()
		if err != nil {
			c.mu.Lock()
			for _, call := range c.pending {
				call.Error = err
				call.Done <- call
			}
			c.pending = make(map[uint32]*poolCall)
			c.mu.Unlock()
			return
		}

		header := frame.Header
		seq := header.SequenceID

		if header.MessageType == protocol.MessageTypeHeartbeat {
			continue
		}

		c.mu.Lock()
		call := c.pending[seq]
		delete(c.pending, seq)
		c.mu.Unlock()

		if call != nil {
			var response protocol.Response
			if err := c.codec.Decode(frame.Body, &response); err != nil {
				call.Error = err
			} else {
				if response.Error != "" {
					call.Error = fmt.Errorf("%s", response.Error)
				} else {
					call.Error = c.codec.Decode(response.Reply, call.Reply)
				}
			}
			call.Done <- call
		}
	}
}

func (c *PooledClient) Call(ctx context.Context, serviceMethod string, args interface{}, reply interface{}) error {
	call := &poolCall{
		ServiceMethod: serviceMethod,
		Args:          args,
		Reply:         reply,
		Done:          make(chan *poolCall, 1),
	}

	c.mu.Lock()
	c.seq++
	call.seq = c.seq
	c.pending[call.seq] = call

	request := &protocol.Request{
		ServiceName: "",
		MethodName:  "",
	}

	for i := len(serviceMethod) - 1; i >= 0; i-- {
		if serviceMethod[i] == '.' {
			request.ServiceName = serviceMethod[:i]
			request.MethodName = serviceMethod[i+1:]
			break
		}
	}

	argsBytes, err := c.codec.Encode(args)
	if err != nil {
		c.mu.Unlock()
		return err
	}
	request.Params = argsBytes

	requestBytes, err := c.codec.Encode(request)
	if err != nil {
		c.mu.Unlock()
		return err
	}

	header := protocol.NewRequestHeader(call.seq, uint32(len(requestBytes)))
	frame := protocol.NewFrame(header, requestBytes)

	_, err = c.conn.Write(frame.Encode())
	if err != nil {
		delete(c.pending, call.seq)
		c.mu.Unlock()
		return err
	}

	c.mu.Unlock()

	select {
	case <-ctx.Done():
		c.mu.Lock()
		delete(c.pending, call.seq)
		c.mu.Unlock()
		return ctx.Err()
	case <-call.Done:
		return call.Error
	}
}

func (c *PooledClient) Close() error {
	return c.pool.Put(c.conn)
}
