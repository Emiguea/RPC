package transport

import (
	"context"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/rpc-framework/rpc"
)

const (
	ProtocolTCP  = "tcp"
	ProtocolHTTP = "http"
)

type Transport interface {
	Dial(addr string, timeout time.Duration) (io.ReadWriteCloser, error)
	ListenAndServe(addr string, server *rpc.Server) error
	Protocol() string
}

type TCPTransport struct{}

func NewTCPTransport() *TCPTransport {
	return &TCPTransport{}
}

func (t *TCPTransport) Protocol() string {
	return ProtocolTCP
}

func (t *TCPTransport) Dial(addr string, timeout time.Duration) (io.ReadWriteCloser, error) {
	return net.DialTimeout("tcp", addr, timeout)
}

func (t *TCPTransport) ListenAndServe(addr string, server *rpc.Server) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go server.ServeConn(conn)
	}
}

type HTTPTransport struct {
	path string
}

func NewHTTPTransport() *HTTPTransport {
	return &HTTPTransport{
		path: "/_rpc_",
	}
}

func NewHTTPTransportWithPath(path string) *HTTPTransport {
	return &HTTPTransport{
		path: path,
	}
}

func (t *HTTPTransport) Protocol() string {
	return ProtocolHTTP
}

type httpConn struct {
	r      io.Reader
	w      io.Writer
	closer io.Closer
}

func (c *httpConn) Read(p []byte) (n int, err error) {
	return c.r.Read(p)
}

func (c *httpConn) Write(p []byte) (n int, err error) {
	return c.w.Write(p)
}

func (c *httpConn) Close() error {
	if c.closer != nil {
		return c.closer.Close()
	}
	return nil
}

func (t *HTTPTransport) Dial(addr string, timeout time.Duration) (io.ReadWriteCloser, error) {
	client := &http.Client{
		Timeout: timeout,
	}

	pipeReader, pipeWriter := io.Pipe()

	go func() {
		defer pipeWriter.Close()
		
		req, err := http.NewRequest("POST", "http://"+addr+t.path, pipeReader)
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", "application/octet-stream")
		req.Header.Set("Connection", "keep-alive")

		resp, err := client.Do(req)
		if err != nil {
			return
		}
		defer resp.Body.Close()

		io.Copy(pipeWriter, resp.Body)
	}()

	return &httpConn{
		r: pipeReader,
		w: pipeWriter,
	}, nil
}

type httpHandler struct {
	server *rpc.Server
}

func (h *httpHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	conn := &httpConn{
		r: r.Body,
		w: w,
	}

	h.server.ServeConn(conn)
}

func (t *HTTPTransport) ListenAndServe(addr string, server *rpc.Server) error {
	handler := &httpHandler{server: server}
	http.Handle(t.path, handler)
	return http.ListenAndServe(addr, nil)
}

type TransportManager struct {
	transports map[string]Transport
}

func NewTransportManager() *TransportManager {
	return &TransportManager{
		transports: make(map[string]Transport),
	}
}

func (m *TransportManager) Register(protocol string, transport Transport) {
	m.transports[protocol] = transport
}

func (m *TransportManager) Get(protocol string) (Transport, bool) {
	transport, ok := m.transports[protocol]
	return transport, ok
}

func (m *TransportManager) Dial(protocol, addr string, timeout time.Duration) (io.ReadWriteCloser, error) {
	transport, ok := m.transports[protocol]
	if !ok {
		return nil, ErrUnsupportedProtocol
	}
	return transport.Dial(addr, timeout)
}

func (m *TransportManager) ListenAndServe(protocol, addr string, server *rpc.Server) error {
	transport, ok := m.transports[protocol]
	if !ok {
		return ErrUnsupportedProtocol
	}
	return transport.ListenAndServe(addr, server)
}

func DefaultTransportManager() *TransportManager {
	m := NewTransportManager()
	m.Register(ProtocolTCP, NewTCPTransport())
	m.Register(ProtocolHTTP, NewHTTPTransport())
	return m
}

type ClientOptions struct {
	Protocol    string
	Addr        string
	Timeout     time.Duration
	DialTimeout time.Duration
}

type RPCClient struct {
	*rpc.Client
	transport Transport
	options   ClientOptions
}

func NewRPCClient(options ClientOptions) (*RPCClient, error) {
	tm := DefaultTransportManager()
	transport, ok := tm.Get(options.Protocol)
	if !ok {
		return nil, ErrUnsupportedProtocol
	}

	if options.DialTimeout == 0 {
		options.DialTimeout = 5 * time.Second
	}

	conn, err := transport.Dial(options.Addr, options.DialTimeout)
	if err != nil {
		return nil, err
	}

	client := rpc.NewClient(conn)

	return &RPCClient{
		Client:    client,
		transport: transport,
		options:   options,
	}, nil
}

func (c *RPCClient) CallWithTimeout(ctx context.Context, serviceMethod string, args interface{}, reply interface{}) error {
	if c.options.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.options.Timeout)
		defer cancel()
	}
	return c.Client.Call(ctx, serviceMethod, args, reply)
}

type RPCServer struct {
	*rpc.Server
	transport Transport
	protocol  string
	addr      string
}

func NewRPCServer(protocol, addr string) *RPCServer {
	tm := DefaultTransportManager()
	transport, _ := tm.Get(protocol)

	return &RPCServer{
		Server:    rpc.NewServer(),
		transport: transport,
		protocol:  protocol,
		addr:      addr,
	}
}

func (s *RPCServer) Start() error {
	if s.transport == nil {
		return ErrUnsupportedProtocol
	}
	return s.transport.ListenAndServe(s.addr, s.Server)
}
