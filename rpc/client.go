package rpc

import (
	"context"
	"fmt"
	"io"
	"reflect"
	"sync"
	"sync/atomic"

	"github.com/rpc-framework/protocol"
)

type Service struct {
	name     string
	receiver reflect.Value
	typ      reflect.Type
	methods  map[string]*MethodType
}

type MethodType struct {
	method    reflect.Method
	ArgType   reflect.Type
	ReplyType reflect.Type
}

type Server struct {
	services map[string]*Service
	mu       sync.RWMutex
	seq      uint32
}

func NewServer() *Server {
	return &Server{
		services: make(map[string]*Service),
	}
}

func (s *Server) Register(receiver interface{}) error {
	return s.RegisterName("", receiver)
}

func (s *Server) RegisterName(name string, receiver interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	typ := reflect.TypeOf(receiver)
	rcvr := reflect.ValueOf(receiver)

	if name == "" {
		name = reflect.Indirect(rcvr).Type().Name()
	}

	if name == "" {
		return fmt.Errorf("rpc: no service name for type %s", typ.String())
	}

	if _, present := s.services[name]; present {
		return fmt.Errorf("rpc: service already defined: %s", name)
	}

	service := &Service{
		name:     name,
		receiver: rcvr,
		typ:      typ,
		methods:  make(map[string]*MethodType),
	}

	for m := 0; m < typ.NumMethod(); m++ {
		method := typ.Method(m)
		mtype := method.Type
		mname := method.Name

		if method.PkgPath != "" {
			continue
		}

		if mtype.NumIn() != 3 {
			continue
		}

		argType := mtype.In(1)
		replyType := mtype.In(2)

		if replyType.Kind() != reflect.Ptr {
			continue
		}

		if mtype.NumOut() != 1 {
			continue
		}

		if returnType := mtype.Out(0); returnType != reflect.TypeOf((*error)(nil)).Elem() {
			continue
		}

		service.methods[mname] = &MethodType{
			method:    method,
			ArgType:   argType,
			ReplyType: replyType.Elem(),
		}
	}

	if len(service.methods) == 0 {
		return fmt.Errorf("rpc: %s has no exported methods of suitable type", name)
	}

	s.services[name] = service
	return nil
}

func (s *Server) ServeConn(conn io.ReadWriteCloser) {
	codec := protocol.NewGobCodec()
	decoder := protocol.NewFrameDecoder(conn)

	for {
		frame, err := decoder.ReadFrame()
		if err != nil {
			if err != io.EOF {
				fmt.Printf("rpc: read frame error: %v\n", err)
			}
			return
		}

		header := frame.Header

		if header.MessageType == protocol.MessageTypeHeartbeat {
			responseHeader := protocol.NewHeartbeatHeader(header.SequenceID)
			responseFrame := protocol.NewFrame(responseHeader, nil)
			conn.Write(responseFrame.Encode())
			continue
		}

		var request protocol.Request
		if err := codec.Decode(frame.Body, &request); err != nil {
			fmt.Printf("rpc: decode request error: %v\n", err)
			continue
		}

		s.mu.RLock()
		service, ok := s.services[request.ServiceName]
		s.mu.RUnlock()

		if !ok {
			s.sendError(conn, header.SequenceID, fmt.Sprintf("rpc: can't find service %s", request.ServiceName))
			continue
		}

		mtype, ok := service.methods[request.MethodName]
		if !ok {
			s.sendError(conn, header.SequenceID, fmt.Sprintf("rpc: can't find method %s.%s", request.ServiceName, request.MethodName))
			continue
		}

		go s.handleRequest(conn, header.SequenceID, service, mtype, request)
	}
}

func (s *Server) handleRequest(conn io.ReadWriteCloser, seq uint32, service *Service, mtype *MethodType, request protocol.Request) {
	codec := protocol.NewGobCodec()

	argv := reflect.New(mtype.ArgType)
	replyv := reflect.New(mtype.ReplyType)

	if mtype.ArgType.Kind() == reflect.Ptr {
		argv = argv.Elem()
	}

	if err := codec.Decode(request.Params, argv.Interface()); err != nil {
		s.sendError(conn, seq, fmt.Sprintf("rpc: reading parameters: %v", err))
		return
	}

	ctx := context.Background()
	var returns []reflect.Value

	if mtype.method.Type.In(1).Implements(reflect.TypeOf((*context.Context)(nil)).Elem()) {
		returns = mtype.method.Func.Call([]reflect.Value{service.receiver, reflect.ValueOf(ctx), argv, replyv})
	} else {
		returns = mtype.method.Func.Call([]reflect.Value{service.receiver, argv, replyv})
	}

	errInter := returns[0].Interface()
	errmsg := ""
	if errInter != nil {
		errmsg = errInter.(error).Error()
	}

	response := &protocol.Response{
		ServiceMethod: request.ServiceName + "." + request.MethodName,
		Error:         errmsg,
	}

	if errmsg == "" {
		replyBytes, err := codec.Encode(replyv.Interface())
		if err != nil {
			s.sendError(conn, seq, fmt.Sprintf("rpc: encoding response: %v", err))
			return
		}
		response.Reply = replyBytes
	}

	responseBytes, err := codec.Encode(response)
	if err != nil {
		s.sendError(conn, seq, fmt.Sprintf("rpc: encoding response: %v", err))
		return
	}

	status := byte(0)
	if errmsg != "" {
		status = 1
	}

	responseHeader := protocol.NewResponseHeader(seq, uint32(len(responseBytes)), status)
	responseFrame := protocol.NewFrame(responseHeader, responseBytes)
	conn.Write(responseFrame.Encode())
}

func (s *Server) sendError(conn io.ReadWriteCloser, seq uint32, errmsg string) {
	codec := protocol.NewGobCodec()
	response := &protocol.Response{
		Error: errmsg,
	}
	responseBytes, _ := codec.Encode(response)
	responseHeader := protocol.NewResponseHeader(seq, uint32(len(responseBytes)), 1)
	responseFrame := protocol.NewFrame(responseHeader, responseBytes)
	conn.Write(responseFrame.Encode())
}

type Client struct {
	conn    io.ReadWriteCloser
	codec   protocol.Codec
	seq     uint32
	mu      sync.Mutex
	pending map[uint32]*Call
	closing bool
	shutdown bool
}

type Call struct {
	ServiceMethod string
	Args          interface{}
	Reply         interface{}
	Error         error
	Done          chan *Call
	seq           uint32
}

func (call *Call) done() {
	select {
	case call.Done <- call:
	default:
	}
}

func NewClient(conn io.ReadWriteCloser) *Client {
	client := &Client{
		conn:    conn,
		codec:   protocol.NewGobCodec(),
		pending: make(map[uint32]*Call),
	}
	go client.input()
	return client
}

func (client *Client) input() {
	decoder := protocol.NewFrameDecoder(client.conn)

	for {
		frame, err := decoder.ReadFrame()
		if err != nil {
			client.mu.Lock()
			client.shutdown = true
			if err == io.EOF {
				if !client.closing {
					err = io.ErrUnexpectedEOF
				}
			}
			for _, call := range client.pending {
				call.Error = err
				call.done()
			}
			client.mu.Unlock()
			return
		}

		header := frame.Header
		seq := header.SequenceID

		if header.MessageType == protocol.MessageTypeHeartbeat {
			continue
		}

		client.mu.Lock()
		call := client.pending[seq]
		delete(client.pending, seq)
		client.mu.Unlock()

		var response protocol.Response
		if err := client.codec.Decode(frame.Body, &response); err != nil {
			if call != nil {
				call.Error = err
				call.done()
			}
			continue
		}

		if call != nil {
			if response.Error != "" {
				call.Error = fmt.Errorf("%s", response.Error)
			} else {
				call.Error = client.codec.Decode(response.Reply, call.Reply)
			}
			call.done()
		}
	}
}

func (client *Client) Go(serviceMethod string, args interface{}, reply interface{}, done chan *Call) *Call {
	call := new(Call)
	call.ServiceMethod = serviceMethod
	call.Args = args
	call.Reply = reply
	if done == nil {
		done = make(chan *Call, 10)
	} else {
		if cap(done) == 0 {
			panic("rpc: done channel is unbuffered")
		}
	}
	call.Done = done

	client.send(call)
	return call
}

func (client *Client) Call(ctx context.Context, serviceMethod string, args interface{}, reply interface{}) error {
	call := client.Go(serviceMethod, args, reply, make(chan *Call, 1))
	select {
	case <-ctx.Done():
		client.mu.Lock()
		delete(client.pending, call.seq)
		client.mu.Unlock()
		return ctx.Err()
	case <-call.Done:
		return call.Error
	}
}

func (client *Client) send(call *Call) {
	client.mu.Lock()
	defer client.mu.Unlock()

	if client.shutdown || client.closing {
		call.Error = fmt.Errorf("rpc: client is shutdown")
		call.done()
		return
	}

	seq := atomic.AddUint32(&client.seq, 1)
	call.seq = seq
	client.pending[seq] = call

	request := &protocol.Request{
		ServiceName: call.ServiceMethod[:len(call.ServiceMethod)-len(".")-1],
		MethodName:  call.ServiceMethod[len(call.ServiceMethod)-len(".")+1:],
	}

	// Find the dot to split service and method
	for i := len(call.ServiceMethod) - 1; i >= 0; i-- {
		if call.ServiceMethod[i] == '.' {
			request.ServiceName = call.ServiceMethod[:i]
			request.MethodName = call.ServiceMethod[i+1:]
			break
		}
	}

	argsBytes, err := client.codec.Encode(call.Args)
	if err != nil {
		client.pending[seq] = nil
		call.Error = err
		call.done()
		return
	}
	request.Params = argsBytes

	requestBytes, err := client.codec.Encode(request)
	if err != nil {
		client.pending[seq] = nil
		call.Error = err
		call.done()
		return
	}

	header := protocol.NewRequestHeader(seq, uint32(len(requestBytes)))
	frame := protocol.NewFrame(header, requestBytes)

	_, err = client.conn.Write(frame.Encode())
	if err != nil {
		client.pending[seq] = nil
		call.Error = err
		call.done()
		return
	}
}

func (client *Client) Close() error {
	client.mu.Lock()
	if client.closing {
		client.mu.Unlock()
		return nil
	}
	client.closing = true
	client.mu.Unlock()
	return client.conn.Close()
}
