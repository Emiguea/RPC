package proxy

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/rpc-framework/circuitbreaker"
	"github.com/rpc-framework/pool"
	"github.com/rpc-framework/protocol"
	"github.com/rpc-framework/registry"
	"github.com/rpc-framework/transport"
)

type ServiceProxy struct {
	serviceName     string
	registryClient  *registry.HTTPClient
	poolManager     *pool.PoolManager
	circuitBreaker  *circuitbreaker.CircuitBreaker
	retryConfig     *circuitbreaker.RetryConfig
	loadBalancer    LoadBalancer
	timeout         time.Duration
}

type LoadBalancer interface {
	Select(instances []*registry.ServiceInstance) *registry.ServiceInstance
}

type RoundRobinBalancer struct {
	index int
	mu    sync.Mutex
}

func (r *RoundRobinBalancer) Select(instances []*registry.ServiceInstance) *registry.ServiceInstance {
	if len(instances) == 0 {
		return nil
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	instance := instances[r.index%len(instances)]
	r.index++
	return instance
}

type RandomBalancer struct{}

func (r *RandomBalancer) Select(instances []*registry.ServiceInstance) *registry.ServiceInstance {
	if len(instances) == 0 {
		return nil
	}

	index := rand.Intn(len(instances))
	return instances[index]
}

type WeightedRoundRobinBalancer struct{}

func (w *WeightedRoundRobinBalancer) Select(instances []*registry.ServiceInstance) *registry.ServiceInstance {
	if len(instances) == 0 {
		return nil
	}

	totalWeight := 0
	for _, instance := range instances {
		totalWeight += instance.Weight
	}

	if totalWeight == 0 {
		return instances[0]
	}

	index := rand.Intn(totalWeight)
	currentWeight := 0

	for _, instance := range instances {
		currentWeight += instance.Weight
		if currentWeight > index {
			return instance
		}
	}

	return instances[len(instances)-1]
}

type ProxyConfig struct {
	ServiceName     string
	RegistryAddr    string
	PoolConfig      *pool.PoolConfig
	CircuitBreaker  *circuitbreaker.CircuitBreaker
	RetryConfig     *circuitbreaker.RetryConfig
	LoadBalancer    LoadBalancer
	Timeout         time.Duration
}

func NewServiceProxy(config ProxyConfig) (*ServiceProxy, error) {
	if config.ServiceName == "" {
		return nil, fmt.Errorf("service name is required")
	}

	if config.RegistryAddr == "" {
		return nil, fmt.Errorf("registry address is required")
	}

	proxy := &ServiceProxy{
		serviceName:    config.ServiceName,
		registryClient: registry.NewHTTPClient(config.RegistryAddr),
		poolManager:    pool.NewPoolManager(config.PoolConfig),
		circuitBreaker: config.CircuitBreaker,
		retryConfig:    config.RetryConfig,
		loadBalancer:   config.LoadBalancer,
		timeout:        config.Timeout,
	}

	if proxy.circuitBreaker == nil {
		proxy.circuitBreaker = circuitbreaker.DefaultCircuitBreaker(config.ServiceName)
	}

	if proxy.retryConfig == nil {
		proxy.retryConfig = circuitbreaker.DefaultRetryConfig
	}

	if proxy.loadBalancer == nil {
		proxy.loadBalancer = &RoundRobinBalancer{}
	}

	if proxy.timeout == 0 {
		proxy.timeout = 5 * time.Second
	}

	return proxy, nil
}

func (p *ServiceProxy) Call(ctx context.Context, methodName string, args interface{}, reply interface{}) error {
	if p.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, p.timeout)
		defer cancel()
	}

	operation := func() error {
		return p.doCall(ctx, methodName, args, reply)
	}

	if p.circuitBreaker != nil {
		_, err := p.circuitBreaker.Execute(func() (interface{}, error) {
			err := circuitbreaker.Retry(ctx, operation, p.retryConfig)
			return nil, err
		})
		return err
	}

	return circuitbreaker.Retry(ctx, operation, p.retryConfig)
}

func (p *ServiceProxy) doCall(ctx context.Context, methodName string, args interface{}, reply interface{}) error {
	instances, err := p.registryClient.Discover(p.serviceName)
	if err != nil {
		return err
	}

	if len(instances) == 0 {
		return registry.ErrNoHealthyInstance
	}

	instance := p.loadBalancer.Select(instances)
	if instance == nil {
		return registry.ErrNoHealthyInstance
	}

	addr := fmt.Sprintf("%s:%d", instance.Address, instance.Port)
	protocol := instance.Protocol
	if protocol == "" {
		protocol = transport.ProtocolTCP
	}

	pool := p.poolManager.GetPool(addr, protocol)
	client, err := pool.NewPooledClient(pool)
	if err != nil {
		return err
	}
	defer client.Close()

	serviceMethod := fmt.Sprintf("%s.%s", p.serviceName, methodName)
	return client.Call(ctx, serviceMethod, args, reply)
}

func (p *ServiceProxy) Close() {
	p.poolManager.Shutdown()
}

type DynamicProxy struct {
	target      interface{}
	serviceName string
	proxy       *ServiceProxy
}

func NewDynamicProxy(target interface{}, config ProxyConfig) (*DynamicProxy, error) {
	proxy, err := NewServiceProxy(config)
	if err != nil {
		return nil, err
	}

	return &DynamicProxy{
		target:      target,
		serviceName: config.ServiceName,
		proxy:       proxy,
	}, nil
}

func (d *DynamicProxy) Invoke(ctx context.Context, methodName string, args ...interface{}) (interface{}, error) {
	targetType := reflect.TypeOf(d.target)
	if targetType.Kind() != reflect.Ptr {
		return nil, fmt.Errorf("target must be a pointer")
	}

	targetElem := targetType.Elem()
	if targetElem.Kind() != reflect.Struct {
		return nil, fmt.Errorf("target must point to a struct")
	}

	method, found := targetElem.MethodByName(methodName)
	if !found {
		return nil, fmt.Errorf("method %s not found", methodName)
	}

	methodType := method.Type
	numIn := methodType.NumIn()

	if len(args) != numIn-1 {
		return nil, fmt.Errorf("expected %d arguments, got %d", numIn-1, len(args))
	}

	var argsValue interface{}
	if numIn == 2 {
		argsValue = args[0]
	} else {
		argsMap := make(map[string]interface{})
		for i := 1; i < numIn; i++ {
			argsMap[fmt.Sprintf("arg%d", i)] = args[i-1]
		}
		argsValue = argsMap
	}

	var replyValue interface{}
	if methodType.NumOut() > 0 {
		replyType := methodType.Out(0)
		replyValue = reflect.New(replyType).Interface()
	}

	if err := d.proxy.Call(ctx, methodName, argsValue, replyValue); err != nil {
		return nil, err
	}

	if replyValue != nil {
		return reflect.ValueOf(replyValue).Elem().Interface(), nil
	}

	return nil, nil
}

type ServiceDescriptor struct {
	ServiceName string
	Methods     map[string]*MethodDescriptor
}

type MethodDescriptor struct {
	Name       string
	ArgType    reflect.Type
	ReplyType  reflect.Type
}

func GenerateServiceDescriptor(service interface{}) *ServiceDescriptor {
	serviceType := reflect.TypeOf(service)
	if serviceType.Kind() == reflect.Ptr {
		serviceType = serviceType.Elem()
	}

	descriptor := &ServiceDescriptor{
		ServiceName: serviceType.Name(),
		Methods:     make(map[string]*MethodDescriptor),
	}

	for i := 0; i < serviceType.NumMethod(); i++ {
		method := serviceType.Method(i)
		methodType := method.Type

		if method.PkgPath != "" {
			continue
		}

		if methodType.NumIn() < 3 || methodType.NumOut() != 1 {
			continue
		}

		descriptor.Methods[method.Name] = &MethodDescriptor{
			Name:       method.Name,
			ArgType:    methodType.In(1),
			ReplyType:  methodType.In(2).Elem(),
		}
	}

	return descriptor
}

type ClientStub struct {
	descriptor *ServiceDescriptor
	proxy      *ServiceProxy
}

func NewClientStub(descriptor *ServiceDescriptor, config ProxyConfig) (*ClientStub, error) {
	config.ServiceName = descriptor.ServiceName
	proxy, err := NewServiceProxy(config)
	if err != nil {
		return nil, err
	}

	return &ClientStub{
		descriptor: descriptor,
		proxy:      proxy,
	}, nil
}

func (s *ClientStub) Call(ctx context.Context, methodName string, args interface{}, reply interface{}) error {
	if _, ok := s.descriptor.Methods[methodName]; !ok {
		return fmt.Errorf("method %s not found in service %s", methodName, s.descriptor.ServiceName)
	}

	return s.proxy.Call(ctx, methodName, args, reply)
}

func (s *ClientStub) Close() {
	s.proxy.Close()
}

var (
	rand = struct {
		Intn func(n int) int
	}{
		Intn: func(n int) int {
			return int(time.Now().UnixNano() % int64(n))
		},
	}
	sync = struct {
		Mutex sync.Mutex
	}{}
)
