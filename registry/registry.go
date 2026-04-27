package registry

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

type ServiceInstance struct {
	ID          string            `json:"id"`
	ServiceName string            `json:"service_name"`
	Address     string            `json:"address"`
	Port        int               `json:"port"`
	Protocol    string            `json:"protocol"`
	Weight      int               `json:"weight"`
	Metadata    map[string]string `json:"metadata"`
	RegisterAt  time.Time         `json:"register_at"`
	LastHeartbeat time.Time       `json:"last_heartbeat"`
	Status      ServiceStatus     `json:"status"`
}

type ServiceStatus string

const (
	StatusHealthy   ServiceStatus = "healthy"
	StatusUnhealthy ServiceStatus = "unhealthy"
	StatusOffline   ServiceStatus = "offline"
)

type ServiceRegistry interface {
	Register(instance *ServiceInstance) error
	Unregister(serviceName, instanceID string) error
	Discover(serviceName string) ([]*ServiceInstance, error)
	ListServices() map[string][]*ServiceInstance
	Heartbeat(serviceName, instanceID string) error
}

type MemoryRegistry struct {
	services map[string]map[string]*ServiceInstance
	mu       sync.RWMutex
	ttl      time.Duration
}

func NewMemoryRegistry() *MemoryRegistry {
	r := &MemoryRegistry{
		services: make(map[string]map[string]*ServiceInstance),
		ttl:      30 * time.Second,
	}
	go r.healthCheck()
	return r
}

func (r *MemoryRegistry) healthCheck() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		r.mu.Lock()
		for _, instances := range r.services {
			for _, instance := range instances {
				if time.Since(instance.LastHeartbeat) > r.ttl {
					instance.Status = StatusUnhealthy
				}
			}
		}
		r.mu.Unlock()
	}
}

func (r *MemoryRegistry) Register(instance *ServiceInstance) error {
	if instance.ServiceName == "" {
		return ErrEmptyServiceName
	}
	if instance.ID == "" {
		return ErrEmptyInstanceID
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.services[instance.ServiceName]; !ok {
		r.services[instance.ServiceName] = make(map[string]*ServiceInstance)
	}

	instance.RegisterAt = time.Now()
	instance.LastHeartbeat = time.Now()
	instance.Status = StatusHealthy
	r.services[instance.ServiceName][instance.ID] = instance

	return nil
}

func (r *MemoryRegistry) Unregister(serviceName, instanceID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if instances, ok := r.services[serviceName]; ok {
		if instance, ok := instances[instanceID]; ok {
			instance.Status = StatusOffline
			delete(instances, instanceID)
			if len(instances) == 0 {
				delete(r.services, serviceName)
			}
			return nil
		}
	}

	return ErrInstanceNotFound
}

func (r *MemoryRegistry) Discover(serviceName string) ([]*ServiceInstance, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if instances, ok := r.services[serviceName]; ok {
		result := make([]*ServiceInstance, 0, len(instances))
		for _, instance := range instances {
			if instance.Status == StatusHealthy {
				result = append(result, instance)
			}
		}
		if len(result) == 0 {
			return nil, ErrNoHealthyInstance
		}
		return result, nil
	}

	return nil, ErrServiceNotFound
}

func (r *MemoryRegistry) ListServices() map[string][]*ServiceInstance {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make(map[string][]*ServiceInstance)
	for name, instances := range r.services {
		result[name] = make([]*ServiceInstance, 0, len(instances))
		for _, instance := range instances {
			result[name] = append(result[name], instance)
		}
	}
	return result
}

func (r *MemoryRegistry) Heartbeat(serviceName, instanceID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if instances, ok := r.services[serviceName]; ok {
		if instance, ok := instances[instanceID]; ok {
			instance.LastHeartbeat = time.Now()
			instance.Status = StatusHealthy
			return nil
		}
	}

	return ErrInstanceNotFound
}

type HTTPServer struct {
	registry ServiceRegistry
	server   *http.Server
	addr     string
}

func NewHTTPServer(registry ServiceRegistry, addr string) *HTTPServer {
	return &HTTPServer{
		registry: registry,
		addr:     addr,
	}
}

func (s *HTTPServer) registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var instance ServiceInstance
	if err := json.NewDecoder(r.Body).Decode(&instance); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := s.registry.Register(&instance); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *HTTPServer) unregisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ServiceName string `json:"service_name"`
		InstanceID  string `json:"instance_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := s.registry.Unregister(req.ServiceName, req.InstanceID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *HTTPServer) discoverHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	serviceName := r.URL.Query().Get("service_name")
	if serviceName == "" {
		http.Error(w, "service_name required", http.StatusBadRequest)
		return
	}

	instances, err := s.registry.Discover(serviceName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(instances)
}

func (s *HTTPServer) listHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	services := s.registry.ListServices()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(services)
}

func (s *HTTPServer) heartbeatHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ServiceName string `json:"service_name"`
		InstanceID  string `json:"instance_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := s.registry.Heartbeat(req.ServiceName, req.InstanceID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *HTTPServer) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/register", s.registerHandler)
	mux.HandleFunc("/unregister", s.unregisterHandler)
	mux.HandleFunc("/discover", s.discoverHandler)
	mux.HandleFunc("/list", s.listHandler)
	mux.HandleFunc("/heartbeat", s.heartbeatHandler)

	s.server = &http.Server{
		Addr:    s.addr,
		Handler: mux,
	}

	return s.server.ListenAndServe()
}

func (s *HTTPServer) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

type HTTPClient struct {
	addr string
}

func NewHTTPClient(addr string) *HTTPClient {
	return &HTTPClient{addr: addr}
}

func (c *HTTPClient) Register(instance *ServiceInstance) error {
	body, err := json.Marshal(instance)
	if err != nil {
		return err
	}

	resp, err := http.Post("http://"+c.addr+"/register", "application/json", net.Buffers{body})
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("register failed: %d", resp.StatusCode)
	}

	return nil
}

func (c *HTTPClient) Unregister(serviceName, instanceID string) error {
	req := map[string]string{
		"service_name": serviceName,
		"instance_id":  instanceID,
	}
	body, err := json.Marshal(req)
	if err != nil {
		return err
	}

	resp, err := http.Post("http://"+c.addr+"/unregister", "application/json", net.Buffers{body})
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unregister failed: %d", resp.StatusCode)
	}

	return nil
}

func (c *HTTPClient) Discover(serviceName string) ([]*ServiceInstance, error) {
	resp, err := http.Get("http://" + c.addr + "/discover?service_name=" + serviceName)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("discover failed: %d", resp.StatusCode)
	}

	var instances []*ServiceInstance
	if err := json.NewDecoder(resp.Body).Decode(&instances); err != nil {
		return nil, err
	}

	return instances, nil
}

func (c *HTTPClient) Heartbeat(serviceName, instanceID string) error {
	req := map[string]string{
		"service_name": serviceName,
		"instance_id":  instanceID,
	}
	body, err := json.Marshal(req)
	if err != nil {
		return err
	}

	resp, err := http.Post("http://"+c.addr+"/heartbeat", "application/json", net.Buffers{body})
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("heartbeat failed: %d", resp.StatusCode)
	}

	return nil
}
