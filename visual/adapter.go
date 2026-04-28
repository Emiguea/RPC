package visual

import (
	"fmt"
	"time"
)

type NodeView struct {
	ID           string
	Name         string
	NodeType     NodeType
	Status       string
	IP           string
	Port         int
	Metadata     map[string]string
	DisplayColor string
	StatusColor  string
	DisplayName  string
	DisplayIP    string
	ExtraInfo    string
}

type LayerView struct {
	LayerName    string
	LayerColor   string
	Nodes        []*NodeView
	BoxWidth     int
	BoxHeight    int
	Spacing      int
	LeftPadding  int
	MaxPerRow    int
	Placeholder  string
	ConnectionPositions []int
}

type ConnectionView struct {
	FromID     string
	ToID       string
	Protocol   string
	Status     string
	Latency    time.Duration
	FromLayer  string
	ToLayer    string
	FromIndex  int
	ToIndex    int
}

type DataFlowView struct {
	FromID      string
	ToID        string
	FromName    string
	ToName      string
	Size        int64
	Timestamp   time.Time
	Status      string
	DisplaySize string
	DisplayTime string
	Direction   string
	FlowColor   string
}

type TopologyView struct {
	Layers      []*LayerView
	Connections []*ConnectionView
	DataFlows   []*DataFlowView
	CanvasWidth int
}

type TopologyAdapter interface {
	Adapt(topology *Topology) *TopologyView
}

type StandardTopologyAdapter struct {
	config *RenderConfig
}

func NewStandardTopologyAdapter(config *RenderConfig) *StandardTopologyAdapter {
	if config == nil {
		config = DefaultRenderConfig()
	}
	return &StandardTopologyAdapter{config: config}
}

func (a *StandardTopologyAdapter) Adapt(topology *Topology) *TopologyView {
	view := &TopologyView{
		CanvasWidth: a.config.CanvasWidth,
		Layers:      make([]*LayerView, 0),
		Connections: make([]*ConnectionView, 0),
		DataFlows:   make([]*DataFlowView, 0),
	}

	nodes := topology.GetNodes()
	nodesByType := a.groupNodesByType(nodes)

	view.Layers = append(view.Layers, a.createClientLayerView(nodesByType[NodeTypeClient]))
	view.Layers = append(view.Layers, a.createGatewayLayerView(nodesByType[NodeTypeGateway]))
	view.Layers = append(view.Layers, a.createRegistryLayerView(nodesByType[NodeTypeRegistry]))
	view.Layers = append(view.Layers, a.createServiceLayerView(nodesByType[NodeTypeService]))
	view.Layers = append(view.Layers, a.createDataLayerView(nodesByType[NodeTypeDatabase], nodesByType[NodeTypeCache]))

	connections := topology.GetConnections()
	for _, conn := range connections {
		view.Connections = append(view.Connections, a.adaptConnection(conn, nodes))
	}

	for _, flow := range topology.DataFlows {
		view.DataFlows = append(view.DataFlows, a.adaptDataFlow(flow, nodes))
	}

	return view
}

func (a *StandardTopologyAdapter) groupNodesByType(nodes map[string]*Node) map[NodeType][]*Node {
	result := make(map[NodeType][]*Node)
	for _, node := range nodes {
		result[node.Type] = append(result[node.Type], node)
	}
	return result
}

func (a *StandardTopologyAdapter) adaptNode(node *Node) *NodeView {
	view := &NodeView{
		ID:          node.ID,
		Name:        node.Name,
		NodeType:    node.Type,
		Status:      node.Status,
		IP:          node.IP,
		Port:        node.Port,
		Metadata:    node.Metadata,
		DisplayName: node.Name,
		DisplayIP:   fmt.Sprintf("%s:%d", node.IP, node.Port),
	}

	switch node.Type {
	case NodeTypeClient:
		view.DisplayColor = a.config.ColorTheme.Client
	case NodeTypeGateway:
		view.DisplayColor = a.config.ColorTheme.Gateway
	case NodeTypeRegistry:
		view.DisplayColor = a.config.ColorTheme.Registry
	case NodeTypeService:
		view.DisplayColor = a.config.ColorTheme.Service
	case NodeTypeDatabase:
		view.DisplayColor = a.config.ColorTheme.Database
	case NodeTypeCache:
		view.DisplayColor = a.config.ColorTheme.Cache
	default:
		view.DisplayColor = a.config.ColorTheme.Text
	}

	switch view.Status {
	case "healthy", "active", "connected":
		view.StatusColor = a.config.ColorTheme.Healthy
	case "warning", "degraded":
		view.StatusColor = a.config.ColorTheme.Warning
	case "error", "failed", "disconnected":
		view.StatusColor = a.config.ColorTheme.Error
	default:
		view.StatusColor = a.config.ColorTheme.Text
	}

	if a.config.ShowMetadata && node.Metadata != nil {
		if role, ok := node.Metadata["role"]; ok {
			view.ExtraInfo = fmt.Sprintf("[%s]", role)
		} else if version, ok := node.Metadata["version"]; ok {
			view.ExtraInfo = version
		}
	}

	return view
}

func (a *StandardTopologyAdapter) createClientLayerView(nodes []*Node) *LayerView {
	nodeViews := make([]*NodeView, len(nodes))
	for i, node := range nodes {
		nodeViews[i] = a.adaptNode(node)
	}

	return &LayerView{
		LayerName:           "CLIENT LAYER",
		LayerColor:          a.config.ColorTheme.Client,
		Nodes:               nodeViews,
		BoxWidth:            15,
		BoxHeight:           4,
		Spacing:             8,
		LeftPadding:         4,
		MaxPerRow:           3,
		Placeholder:         "No client nodes",
		ConnectionPositions: []int{3, 5, 7},
	}
}

func (a *StandardTopologyAdapter) createGatewayLayerView(nodes []*Node) *LayerView {
	nodeViews := make([]*NodeView, len(nodes))
	for i, node := range nodes {
		nodeViews[i] = a.adaptNode(node)
	}

	return &LayerView{
		LayerName:           "GATEWAY LAYER",
		LayerColor:          a.config.ColorTheme.Gateway,
		Nodes:               nodeViews,
		BoxWidth:            15,
		BoxHeight:           4,
		Spacing:             8,
		LeftPadding:         14,
		MaxPerRow:           2,
		Placeholder:         "API Gateway",
		ConnectionPositions: []int{3, 5, 7},
	}
}

func (a *StandardTopologyAdapter) createRegistryLayerView(nodes []*Node) *LayerView {
	nodeViews := make([]*NodeView, len(nodes))
	for i, node := range nodes {
		nodeViews[i] = a.adaptNode(node)
	}

	return &LayerView{
		LayerName:           "REGISTRY LAYER",
		LayerColor:          a.config.ColorTheme.Registry,
		Nodes:               nodeViews,
		BoxWidth:            19,
		BoxHeight:           4,
		Spacing:             4,
		LeftPadding:         4,
		MaxPerRow:           3,
		Placeholder:         "RAFT CLUSTER - Service Discovery & Configuration",
		ConnectionPositions: []int{2, 5, 8},
	}
}

func (a *StandardTopologyAdapter) createServiceLayerView(nodes []*Node) *LayerView {
	nodeViews := make([]*NodeView, len(nodes))
	for i, node := range nodes {
		nodeViews[i] = a.adaptNode(node)
	}

	return &LayerView{
		LayerName:           "SERVICE LAYER",
		LayerColor:          a.config.ColorTheme.Service,
		Nodes:               nodeViews,
		BoxWidth:            13,
		BoxHeight:           4,
		Spacing:             2,
		LeftPadding:         2,
		MaxPerRow:           4,
		Placeholder:         "User Service, Order Service, Payment Service, Product Service",
		ConnectionPositions: []int{2, 4, 6, 8},
	}
}

func (a *StandardTopologyAdapter) createDataLayerView(databases, caches []*Node) *LayerView {
	allNodes := make([]*Node, 0)
	for _, db := range databases {
		allNodes = append(allNodes, db)
	}
	for _, cache := range caches {
		allNodes = append(allNodes, cache)
	}

	nodeViews := make([]*NodeView, len(allNodes))
	for i, node := range allNodes {
		nodeViews[i] = a.adaptNode(node)
	}

	return &LayerView{
		LayerName:           "DATA LAYER",
		LayerColor:          a.config.ColorTheme.Database,
		Nodes:               nodeViews,
		BoxWidth:            15,
		BoxHeight:           4,
		Spacing:             4,
		LeftPadding:         10,
		MaxPerRow:           4,
		Placeholder:         "",
		ConnectionPositions: []int{},
	}
}

func (a *StandardTopologyAdapter) adaptConnection(conn *Connection, nodes map[string]*Node) *ConnectionView {
	view := &ConnectionView{
		FromID:   conn.From,
		ToID:     conn.To,
		Protocol: conn.Protocol,
		Status:   conn.Status,
		Latency:  conn.Latency,
	}

	if fromNode, ok := nodes[conn.From]; ok {
		view.FromLayer = string(fromNode.Type)
	}

	if toNode, ok := nodes[conn.To]; ok {
		view.ToLayer = string(toNode.Type)
	}

	return view
}

func (a *StandardTopologyAdapter) adaptDataFlow(flow *DataFlow, nodes map[string]*Node) *DataFlowView {
	view := &DataFlowView{
		FromID:      flow.From,
		ToID:        flow.To,
		Size:        flow.Size,
		Timestamp:   flow.Timestamp,
		Status:      flow.Status,
		DisplaySize: formatSize(flow.Size),
		DisplayTime: flow.Timestamp.Format("15:04:05.000"),
		Direction:   "→",
		FlowColor:   a.config.ColorTheme.Connection,
	}

	if fromNode, ok := nodes[flow.From]; ok {
		view.FromName = fromNode.Name
	} else {
		view.FromName = flow.From
	}

	if toNode, ok := nodes[flow.To]; ok {
		view.ToName = toNode.Name
	} else {
		view.ToName = flow.To
	}

	switch flow.Status {
	case "success":
		view.FlowColor = a.config.ColorTheme.Healthy
		view.Direction = "✓"
	case "error":
		view.FlowColor = a.config.ColorTheme.Error
		view.Direction = "✗"
	default:
		view.FlowColor = a.config.ColorTheme.Connection
		view.Direction = "→"
	}

	return view
}

type LayerAdapter interface {
	Adapt(nodes []*Node) *LayerView
}

type NodeViewFactory func(node *Node, config *RenderConfig) *NodeView

func DefaultNodeViewFactory(node *Node, config *RenderConfig) *NodeView {
	adapter := NewStandardTopologyAdapter(config)
	return adapter.adaptNode(node)
}
