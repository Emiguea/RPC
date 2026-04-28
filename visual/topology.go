package visual

import (
	"fmt"
	"sync"
	"time"
)

const (
	ColorBlue    = "\033[38;5;21m"
	ColorCyan    = "\033[38;5;39m"
	ColorGreen   = "\033[38;5;46m"
	ColorYellow  = "\033[38;5;226m"
	ColorOrange  = "\033[38;5;208m"
	ColorRed     = "\033[38;5;196m"
	ColorWhite   = "\033[38;5;255m"
	ColorReset   = "\033[0m"
	ColorDarkBlue = "\033[38;5;17m"
	ColorLightBlue = "\033[38;5;75m"
	Bold         = "\033[1m"
)

type NodeType string

const (
	NodeTypeClient    NodeType = "client"
	NodeTypeGateway   NodeType = "gateway"
	NodeTypeRegistry  NodeType = "registry"
	NodeTypeService   NodeType = "service"
	NodeTypeDatabase  NodeType = "database"
	NodeTypeCache     NodeType = "cache"
)

type Node struct {
	ID       string
	Name     string
	Type     NodeType
	Status   string
	IP       string
	Port     int
	Metadata map[string]string
}

type Connection struct {
	From     string
	To       string
	Protocol string
	Status   string
	Latency  time.Duration
}

type DataFlow struct {
	ID        string
	From      string
	To        string
	Size      int64
	Timestamp time.Time
	Status    string
}

type Topology struct {
	Nodes       map[string]*Node
	Connections []*Connection
	DataFlows   []*DataFlow
	mu          sync.RWMutex
}

func NewTopology() *Topology {
	return &Topology{
		Nodes:       make(map[string]*Node),
		Connections: make([]*Connection, 0),
		DataFlows:   make([]*DataFlow, 0),
	}
}

func (t *Topology) AddNode(node *Node) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Nodes[node.ID] = node
}

func (t *Topology) AddConnection(conn *Connection) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Connections = append(t.Connections, conn)
}

func (t *Topology) AddDataFlow(flow *DataFlow) {
	t.mu.Lock()
	defer t.mu.Unlock()
	flow.Timestamp = time.Now()
	t.DataFlows = append(t.DataFlows, flow)

	if len(t.DataFlows) > 100 {
		t.DataFlows = t.DataFlows[len(t.DataFlows)-100:]
	}
}

func (t *Topology) GetNodes() map[string]*Node {
	t.mu.RLock()
	defer t.mu.RUnlock()
	result := make(map[string]*Node)
	for k, v := range t.Nodes {
		result[k] = v
	}
	return result
}

func (t *Topology) GetConnections() []*Connection {
	t.mu.RLock()
	defer t.mu.RUnlock()
	result := make([]*Connection, len(t.Connections))
	copy(result, t.Connections)
	return result
}

func GetNodeColor(nodeType NodeType) string {
	switch nodeType {
	case NodeTypeClient:
		return ColorCyan
	case NodeTypeGateway:
		return ColorYellow
	case NodeTypeRegistry:
		return ColorOrange
	case NodeTypeService:
		return ColorGreen
	case NodeTypeDatabase:
		return ColorBlue
	case NodeTypeCache:
		return ColorLightBlue
	default:
		return ColorWhite
	}
}

func RenderTopology(topology *Topology) string {
	return defaultRenderer.Render(topology)
}

func RenderDataFlowAnimation(flows []*DataFlow) string {
	adapter := NewStandardTopologyAdapter(nil)
	topology := NewTopology()
	view := adapter.Adapt(topology)

	flowViews := make([]*DataFlowView, len(flows))
	for i, flow := range flows {
		flowViews[i] = adapter.adaptDataFlow(flow, nil)
	}

	renderer := NewTopologyRenderer(nil)
	return renderer.RenderDataFlows(flowViews)
}

func GenerateDemoTopology() *Topology {
	topology := NewTopology()

	topology.AddNode(&Node{
		ID:       "client-1",
		Name:     "Web Client",
		Type:     NodeTypeClient,
		Status:   "healthy",
		IP:       "192.168.1.10",
		Port:     80,
		Metadata: map[string]string{"platform": "web"},
	})

	topology.AddNode(&Node{
		ID:       "client-2",
		Name:     "Mobile App",
		Type:     NodeTypeClient,
		Status:   "healthy",
		IP:       "192.168.1.11",
		Port:     443,
		Metadata: map[string]string{"platform": "mobile"},
	})

	topology.AddNode(&Node{
		ID:       "gateway-1",
		Name:     "API Gateway",
		Type:     NodeTypeGateway,
		Status:   "healthy",
		IP:       "192.168.1.20",
		Port:     8080,
		Metadata: map[string]string{"region": "us-east-1"},
	})

	topology.AddNode(&Node{
		ID:       "registry-1",
		Name:     "Raft Leader",
		Type:     NodeTypeRegistry,
		Status:   "healthy",
		IP:       "192.168.1.30",
		Port:     8500,
		Metadata: map[string]string{"role": "leader", "term": "42"},
	})

	topology.AddNode(&Node{
		ID:       "registry-2",
		Name:     "Raft Follower",
		Type:     NodeTypeRegistry,
		Status:   "healthy",
		IP:       "192.168.1.31",
		Port:     8500,
		Metadata: map[string]string{"role": "follower", "term": "42"},
	})

	topology.AddNode(&Node{
		ID:       "registry-3",
		Name:     "Raft Follower",
		Type:     NodeTypeRegistry,
		Status:   "healthy",
		IP:       "192.168.1.32",
		Port:     8500,
		Metadata: map[string]string{"role": "follower", "term": "42"},
	})

	topology.AddNode(&Node{
		ID:       "service-user",
		Name:     "User Svc",
		Type:     NodeTypeService,
		Status:   "healthy",
		IP:       "192.168.1.40",
		Port:     9001,
		Metadata: map[string]string{"version": "v1.2.0"},
	})

	topology.AddNode(&Node{
		ID:       "service-order",
		Name:     "Order Svc",
		Type:     NodeTypeService,
		Status:   "healthy",
		IP:       "192.168.1.41",
		Port:     9002,
		Metadata: map[string]string{"version": "v1.1.0"},
	})

	topology.AddNode(&Node{
		ID:       "service-payment",
		Name:     "Payment Svc",
		Type:     NodeTypeService,
		Status:   "healthy",
		IP:       "192.168.1.42",
		Port:     9003,
		Metadata: map[string]string{"version": "v1.0.0"},
	})

	topology.AddNode(&Node{
		ID:       "service-product",
		Name:     "Product Svc",
		Type:     NodeTypeService,
		Status:   "healthy",
		IP:       "192.168.1.43",
		Port:     9004,
		Metadata: map[string]string{"version": "v2.0.0"},
	})

	topology.AddNode(&Node{
		ID:       "db-primary",
		Name:     "PostgreSQL",
		Type:     NodeTypeDatabase,
		Status:   "healthy",
		IP:       "192.168.1.50",
		Port:     5432,
		Metadata: map[string]string{"role": "primary"},
	})

	topology.AddNode(&Node{
		ID:       "cache-primary",
		Name:     "Redis",
		Type:     NodeTypeCache,
		Status:   "healthy",
		IP:       "192.168.1.60",
		Port:     6379,
		Metadata: map[string]string{"role": "master"},
	})

	topology.AddConnection(&Connection{
		From:     "client-1",
		To:       "gateway-1",
		Protocol: "HTTP/2",
		Status:   "active",
		Latency:  15 * time.Millisecond,
	})

	topology.AddConnection(&Connection{
		From:     "gateway-1",
		To:       "service-user",
		Protocol: "gRPC",
		Status:   "active",
		Latency:  5 * time.Millisecond,
	})

	topology.AddConnection(&Connection{
		From:     "gateway-1",
		To:       "service-order",
		Protocol: "gRPC",
		Status:   "active",
		Latency:  8 * time.Millisecond,
	})

	topology.AddConnection(&Connection{
		From:     "service-user",
		To:       "db-primary",
		Protocol: "TCP",
		Status:   "active",
		Latency:  2 * time.Millisecond,
	})

	topology.AddConnection(&Connection{
		From:     "service-order",
		To:       "service-payment",
		Protocol: "gRPC",
		Status:   "active",
		Latency:  3 * time.Millisecond,
	})

	return topology
}

func PrintDemoTopology() {
	topology := GenerateDemoTopology()
	fmt.Println(RenderTopology(topology))
}
