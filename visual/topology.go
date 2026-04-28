package visual

import (
	"fmt"
	"strings"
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

func GetStatusColor(status string) string {
	switch strings.ToLower(status) {
	case "healthy", "active", "connected":
		return ColorGreen
	case "warning", "degraded":
		return ColorYellow
	case "error", "failed", "disconnected":
		return ColorRed
	default:
		return ColorWhite
	}
}

func RenderTopology(topology *Topology) string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("%s%s╔══════════════════════════════════════════════════════════════════════════════╗%s\n", Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(fmt.Sprintf("%s%s║%s                    %s%sMICROSERVICES ARCHITECTURE TOPOLOGY%s                    %s%s║%s\n",
		Bold, ColorDarkBlue, ColorReset, Bold, ColorCyan, ColorReset, Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(fmt.Sprintf("%s%s╠══════════════════════════════════════════════════════════════════════════════╣%s\n", Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(fmt.Sprintf("%s%s║%s                                                                                  %s%s║%s\n", Bold, ColorDarkBlue, ColorReset, Bold, ColorDarkBlue, ColorReset))

	builder.WriteString(renderClientLayer(topology))
	builder.WriteString(fmt.Sprintf("%s%s║%s                                                                                  %s%s║%s\n", Bold, ColorDarkBlue, ColorReset, Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(renderConnectionLines(3, 5, 7))
	builder.WriteString(fmt.Sprintf("%s%s║%s                                                                                  %s%s║%s\n", Bold, ColorDarkBlue, ColorReset, Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(renderGatewayLayer(topology))
	builder.WriteString(fmt.Sprintf("%s%s║%s                                                                                  %s%s║%s\n", Bold, ColorDarkBlue, ColorReset, Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(renderConnectionLines(3, 5, 7))
	builder.WriteString(fmt.Sprintf("%s%s║%s                                                                                  %s%s║%s\n", Bold, ColorDarkBlue, ColorReset, Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(renderRegistryLayer(topology))
	builder.WriteString(fmt.Sprintf("%s%s║%s                                                                                  %s%s║%s\n", Bold, ColorDarkBlue, ColorReset, Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(renderConnectionLines(2, 5, 8))
	builder.WriteString(fmt.Sprintf("%s%s║%s                                                                                  %s%s║%s\n", Bold, ColorDarkBlue, ColorReset, Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(renderServiceLayer(topology))
	builder.WriteString(fmt.Sprintf("%s%s║%s                                                                                  %s%s║%s\n", Bold, ColorDarkBlue, ColorReset, Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(renderConnectionLines(2, 4, 6, 8))
	builder.WriteString(fmt.Sprintf("%s%s║%s                                                                                  %s%s║%s\n", Bold, ColorDarkBlue, ColorReset, Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(renderDataLayer(topology))
	builder.WriteString(fmt.Sprintf("%s%s║%s                                                                                  %s%s║%s\n", Bold, ColorDarkBlue, ColorReset, Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(fmt.Sprintf("%s%s╚══════════════════════════════════════════════════════════════════════════════╝%s\n", Bold, ColorDarkBlue, ColorReset))

	return builder.String()
}

func renderClientLayer(topology *Topology) string {
	var builder strings.Builder

	clients := getNodesByType(topology, NodeTypeClient)
	builder.WriteString(fmt.Sprintf("%s%s║%s  ", Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(fmt.Sprintf("%s%s[CLIENT LAYER]%s", Bold, ColorCyan, ColorReset))
	builder.WriteString(strings.Repeat(" ", 65))
	builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(fmt.Sprintf("%s%s║%s                                                                                  %s%s║%s\n", Bold, ColorDarkBlue, ColorReset, Bold, ColorDarkBlue, ColorReset))

	if len(clients) > 0 {
		builder.WriteString(fmt.Sprintf("%s%s║%s    ", Bold, ColorDarkBlue, ColorReset))
		for i, client := range clients {
			if i > 0 {
				builder.WriteString("        ")
			}
			color := GetNodeColor(client.Type)
			statusColor := GetStatusColor(client.Status)
			builder.WriteString(fmt.Sprintf("%s%s┌─────────────┐%s", color, Bold, ColorReset))
		}
		builder.WriteString(strings.Repeat(" ", 80-countNodeWidth(len(clients))))
		builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))

		builder.WriteString(fmt.Sprintf("%s%s║%s    ", Bold, ColorDarkBlue, ColorReset))
		for i, client := range clients {
			if i > 0 {
				builder.WriteString("        ")
			}
			color := GetNodeColor(client.Type)
			statusColor := GetStatusColor(client.Status)
			name := truncate(client.Name, 11)
			builder.WriteString(fmt.Sprintf("%s%s│%s %s%s%-11s%s %s%s│%s", color, Bold, ColorReset, Bold, color, name, ColorReset, statusColor, "●", ColorReset))
		}
		builder.WriteString(strings.Repeat(" ", 80-countNodeWidth(len(clients))))
		builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))

		builder.WriteString(fmt.Sprintf("%s%s║%s    ", Bold, ColorDarkBlue, ColorReset))
		for i, client := range clients {
			if i > 0 {
				builder.WriteString("        ")
			}
			color := GetNodeColor(client.Type)
			ipPort := fmt.Sprintf("%s:%d", client.IP, client.Port)
			ipPort = truncate(ipPort, 11)
			builder.WriteString(fmt.Sprintf("%s%s│%s %s%-11s%s %s%s│%s", color, Bold, ColorReset, ColorWhite, ipPort, ColorReset, color, Bold, ColorReset))
		}
		builder.WriteString(strings.Repeat(" ", 80-countNodeWidth(len(clients))))
		builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))

		builder.WriteString(fmt.Sprintf("%s%s║%s    ", Bold, ColorDarkBlue, ColorReset))
		for i := range clients {
			if i > 0 {
				builder.WriteString("        ")
			}
			color := GetNodeColor(NodeTypeClient)
			builder.WriteString(fmt.Sprintf("%s%s└─────────────┘%s", color, Bold, ColorReset))
		}
		builder.WriteString(strings.Repeat(" ", 80-countNodeWidth(len(clients))))
		builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))
	} else {
		builder.WriteString(fmt.Sprintf("%s%s║%s    %s(No client nodes)%s", Bold, ColorDarkBlue, ColorReset, ColorYellow, ColorReset))
		builder.WriteString(strings.Repeat(" ", 60))
		builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))
	}

	return builder.String()
}

func renderGatewayLayer(topology *Topology) string {
	var builder strings.Builder

	gateways := getNodesByType(topology, NodeTypeGateway)
	builder.WriteString(fmt.Sprintf("%s%s║%s  ", Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(fmt.Sprintf("%s%s[GATEWAY LAYER]%s", Bold, ColorYellow, ColorReset))
	builder.WriteString(strings.Repeat(" ", 64))
	builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(fmt.Sprintf("%s%s║%s                                                                                  %s%s║%s\n", Bold, ColorDarkBlue, ColorReset, Bold, ColorDarkBlue, ColorReset))

	if len(gateways) > 0 {
		builder.WriteString(fmt.Sprintf("%s%s║%s              ", Bold, ColorDarkBlue, ColorReset))
		for i, gw := range gateways {
			if i > 0 {
				builder.WriteString("        ")
			}
			color := GetNodeColor(gw.Type)
			builder.WriteString(fmt.Sprintf("%s%s┌─────────────┐%s", color, Bold, ColorReset))
		}
		builder.WriteString(strings.Repeat(" ", 80-14-countNodeWidth(len(gateways))))
		builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))

		builder.WriteString(fmt.Sprintf("%s%s║%s              ", Bold, ColorDarkBlue, ColorReset))
		for i, gw := range gateways {
			if i > 0 {
				builder.WriteString("        ")
			}
			color := GetNodeColor(gw.Type)
			statusColor := GetStatusColor(gw.Status)
			name := truncate(gw.Name, 11)
			builder.WriteString(fmt.Sprintf("%s%s│%s %s%s%-11s%s %s%s│%s", color, Bold, ColorReset, Bold, color, name, ColorReset, statusColor, "●", ColorReset))
		}
		builder.WriteString(strings.Repeat(" ", 80-14-countNodeWidth(len(gateways))))
		builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))

		builder.WriteString(fmt.Sprintf("%s%s║%s              ", Bold, ColorDarkBlue, ColorReset))
		for i, gw := range gateways {
			if i > 0 {
				builder.WriteString("        ")
			}
			color := GetNodeColor(gw.Type)
			ipPort := fmt.Sprintf("%s:%d", gw.IP, gw.Port)
			ipPort = truncate(ipPort, 11)
			builder.WriteString(fmt.Sprintf("%s%s│%s %s%-11s%s %s%s│%s", color, Bold, ColorReset, ColorWhite, ipPort, ColorReset, color, Bold, ColorReset))
		}
		builder.WriteString(strings.Repeat(" ", 80-14-countNodeWidth(len(gateways))))
		builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))

		builder.WriteString(fmt.Sprintf("%s%s║%s              ", Bold, ColorDarkBlue, ColorReset))
		for i := range gateways {
			if i > 0 {
				builder.WriteString("        ")
			}
			color := GetNodeColor(NodeTypeGateway)
			builder.WriteString(fmt.Sprintf("%s%s└─────────────┘%s", color, Bold, ColorReset))
		}
		builder.WriteString(strings.Repeat(" ", 80-14-countNodeWidth(len(gateways))))
		builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))
	} else {
		builder.WriteString(fmt.Sprintf("%s%s║%s              %s(API Gateway)%s", Bold, ColorDarkBlue, ColorReset, ColorYellow, ColorReset))
		builder.WriteString(strings.Repeat(" ", 54))
		builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))
	}

	return builder.String()
}

func renderRegistryLayer(topology *Topology) string {
	var builder strings.Builder

	registries := getNodesByType(topology, NodeTypeRegistry)
	builder.WriteString(fmt.Sprintf("%s%s║%s  ", Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(fmt.Sprintf("%s%s[REGISTRY LAYER]%s", Bold, ColorOrange, ColorReset))
	builder.WriteString(strings.Repeat(" ", 63))
	builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(fmt.Sprintf("%s%s║%s                                                                                  %s%s║%s\n", Bold, ColorDarkBlue, ColorReset, Bold, ColorDarkBlue, ColorReset))

	if len(registries) > 0 {
		builder.WriteString(fmt.Sprintf("%s%s║%s    ", Bold, ColorDarkBlue, ColorReset))
		for i, reg := range registries {
			if i > 0 {
				builder.WriteString("    ")
			}
			color := GetNodeColor(reg.Type)
			builder.WriteString(fmt.Sprintf("%s%s┌─────────────────┐%s", color, Bold, ColorReset))
		}
		builder.WriteString(strings.Repeat(" ", 80-countRaftNodeWidth(len(registries))))
		builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))

		builder.WriteString(fmt.Sprintf("%s%s║%s    ", Bold, ColorDarkBlue, ColorReset))
		for i, reg := range registries {
			if i > 0 {
				builder.WriteString("    ")
			}
			color := GetNodeColor(reg.Type)
			statusColor := GetStatusColor(reg.Status)
			name := truncate(reg.Name, 15)
			builder.WriteString(fmt.Sprintf("%s%s│%s %s%s%-15s%s %s%s│%s", color, Bold, ColorReset, Bold, color, name, ColorReset, statusColor, "●", ColorReset))
		}
		builder.WriteString(strings.Repeat(" ", 80-countRaftNodeWidth(len(registries))))
		builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))

		builder.WriteString(fmt.Sprintf("%s%s║%s    ", Bold, ColorDarkBlue, ColorReset))
		for i, reg := range registries {
			if i > 0 {
				builder.WriteString("    ")
			}
			color := GetNodeColor(reg.Type)
			role := "FOLLOWER"
			if reg.Metadata != nil && reg.Metadata["role"] == "leader" {
				role = "LEADER"
			}
			ipPort := fmt.Sprintf("%s:%d", reg.IP, reg.Port)
			info := fmt.Sprintf("%s [%s]", truncate(ipPort, 9), role)
			builder.WriteString(fmt.Sprintf("%s%s│%s %s%-15s%s %s%s│%s", color, Bold, ColorReset, ColorWhite, info, ColorReset, color, Bold, ColorReset))
		}
		builder.WriteString(strings.Repeat(" ", 80-countRaftNodeWidth(len(registries))))
		builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))

		builder.WriteString(fmt.Sprintf("%s%s║%s    ", Bold, ColorDarkBlue, ColorReset))
		for i := range registries {
			if i > 0 {
				builder.WriteString("    ")
			}
			color := GetNodeColor(NodeTypeRegistry)
			builder.WriteString(fmt.Sprintf("%s%s└─────────────────┘%s", color, Bold, ColorReset))
		}
		builder.WriteString(strings.Repeat(" ", 80-countRaftNodeWidth(len(registries))))
		builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))
	} else {
		builder.WriteString(fmt.Sprintf("%s%s║%s    %s[RAFT CLUSTER] - Service Discovery & Configuration%s", Bold, ColorDarkBlue, ColorReset, ColorOrange, ColorReset))
		builder.WriteString(strings.Repeat(" ", 30))
		builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))
	}

	return builder.String()
}

func renderServiceLayer(topology *Topology) string {
	var builder strings.Builder

	services := getNodesByType(topology, NodeTypeService)
	builder.WriteString(fmt.Sprintf("%s%s║%s  ", Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(fmt.Sprintf("%s%s[SERVICE LAYER]%s", Bold, ColorGreen, ColorReset))
	builder.WriteString(strings.Repeat(" ", 64))
	builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(fmt.Sprintf("%s%s║%s                                                                                  %s%s║%s\n", Bold, ColorDarkBlue, ColorReset, Bold, ColorDarkBlue, ColorReset))

	if len(services) > 0 {
		rows := (len(services) + 3) / 4
		for row := 0; row < rows; row++ {
			start := row * 4
			end := start + 4
			if end > len(services) {
				end = len(services)
			}
			rowServices := services[start:end]

			builder.WriteString(fmt.Sprintf("%s%s║%s  ", Bold, ColorDarkBlue, ColorReset))
			for _, svc := range rowServices {
				color := GetNodeColor(svc.Type)
				builder.WriteString(fmt.Sprintf("%s%s┌───────────┐%s  ", color, Bold, ColorReset))
			}
			builder.WriteString(strings.Repeat(" ", 80-2-countServiceRowWidth(len(rowServices))))
			builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))

			builder.WriteString(fmt.Sprintf("%s%s║%s  ", Bold, ColorDarkBlue, ColorReset))
			for _, svc := range rowServices {
				color := GetNodeColor(svc.Type)
				statusColor := GetStatusColor(svc.Status)
				name := truncate(svc.Name, 9)
				builder.WriteString(fmt.Sprintf("%s%s│%s %s%s%-9s%s %s%s│%s  ", color, Bold, ColorReset, Bold, color, name, ColorReset, statusColor, "●", ColorReset))
			}
			builder.WriteString(strings.Repeat(" ", 80-2-countServiceRowWidth(len(rowServices))))
			builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))

			builder.WriteString(fmt.Sprintf("%s%s║%s  ", Bold, ColorDarkBlue, ColorReset))
			for _, svc := range rowServices {
				color := GetNodeColor(svc.Type)
				ipPort := fmt.Sprintf("%s:%d", svc.IP, svc.Port)
				ipPort = truncate(ipPort, 9)
				builder.WriteString(fmt.Sprintf("%s%s│%s %s%-9s%s %s%s│%s  ", color, Bold, ColorReset, ColorWhite, ipPort, ColorReset, color, Bold, ColorReset))
			}
			builder.WriteString(strings.Repeat(" ", 80-2-countServiceRowWidth(len(rowServices))))
			builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))

			builder.WriteString(fmt.Sprintf("%s%s║%s  ", Bold, ColorDarkBlue, ColorReset))
			for range rowServices {
				color := GetNodeColor(NodeTypeService)
				builder.WriteString(fmt.Sprintf("%s%s└───────────┘%s  ", color, Bold, ColorReset))
			}
			builder.WriteString(strings.Repeat(" ", 80-2-countServiceRowWidth(len(rowServices))))
			builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))
		}
	} else {
		builder.WriteString(fmt.Sprintf("%s%s║%s    %s(User Service, Order Service, Payment Service, Product Service)%s", Bold, ColorDarkBlue, ColorReset, ColorGreen, ColorReset))
		builder.WriteString(strings.Repeat(" ", 20))
		builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))
	}

	return builder.String()
}

func renderDataLayer(topology *Topology) string {
	var builder strings.Builder

	databases := getNodesByType(topology, NodeTypeDatabase)
	caches := getNodesByType(topology, NodeTypeCache)

	builder.WriteString(fmt.Sprintf("%s%s║%s  ", Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(fmt.Sprintf("%s%s[DATA LAYER]%s", Bold, ColorBlue, ColorReset))
	builder.WriteString(strings.Repeat(" ", 67))
	builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(fmt.Sprintf("%s%s║%s                                                                                  %s%s║%s\n", Bold, ColorDarkBlue, ColorReset, Bold, ColorDarkBlue, ColorReset))

	builder.WriteString(fmt.Sprintf("%s%s║%s          ", Bold, ColorDarkBlue, ColorReset))

	if len(databases) > 0 {
		for _, db := range databases {
			color := GetNodeColor(db.Type)
			statusColor := GetStatusColor(db.Status)
			builder.WriteString(fmt.Sprintf("%s%s┌─────────────┐%s    ", color, Bold, ColorReset))
		}
	} else {
		builder.WriteString(fmt.Sprintf("%s%s┌─────────────┐%s    ", ColorBlue, Bold, ColorReset))
	}

	if len(caches) > 0 {
		for _, cache := range caches {
			color := GetNodeColor(cache.Type)
			builder.WriteString(fmt.Sprintf("%s%s┌─────────────┐%s    ", color, Bold, ColorReset))
		}
	} else {
		builder.WriteString(fmt.Sprintf("%s%s┌─────────────┐%s    ", ColorLightBlue, Bold, ColorReset))
	}

	builder.WriteString(strings.Repeat(" ", 80-10))
	builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))

	builder.WriteString(fmt.Sprintf("%s%s║%s          ", Bold, ColorDarkBlue, ColorReset))

	if len(databases) > 0 {
		for _, db := range databases {
			color := GetNodeColor(db.Type)
			statusColor := GetStatusColor(db.Status)
			name := truncate(db.Name, 11)
			builder.WriteString(fmt.Sprintf("%s%s│%s %s%s%-11s%s %s%s│%s    ", color, Bold, ColorReset, Bold, color, name, ColorReset, statusColor, "●", ColorReset))
		}
	} else {
		builder.WriteString(fmt.Sprintf("%s%s│%s %s%s%-11s%s %s%s│%s    ", ColorBlue, Bold, ColorReset, Bold, ColorBlue, "PostgreSQL", ColorReset, ColorGreen, "●", ColorReset))
	}

	if len(caches) > 0 {
		for _, cache := range caches {
			color := GetNodeColor(cache.Type)
			statusColor := GetStatusColor(cache.Status)
			name := truncate(cache.Name, 11)
			builder.WriteString(fmt.Sprintf("%s%s│%s %s%s%-11s%s %s%s│%s    ", color, Bold, ColorReset, Bold, color, name, ColorReset, statusColor, "●", ColorReset))
		}
	} else {
		builder.WriteString(fmt.Sprintf("%s%s│%s %s%s%-11s%s %s%s│%s    ", ColorLightBlue, Bold, ColorReset, Bold, ColorLightBlue, "Redis", ColorReset, ColorGreen, "●", ColorReset))
	}

	builder.WriteString(strings.Repeat(" ", 80-10))
	builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))

	builder.WriteString(fmt.Sprintf("%s%s║%s          ", Bold, ColorDarkBlue, ColorReset))

	if len(databases) > 0 {
		for _, db := range databases {
			color := GetNodeColor(db.Type)
			ipPort := fmt.Sprintf("%s:%d", db.IP, db.Port)
			ipPort = truncate(ipPort, 11)
			builder.WriteString(fmt.Sprintf("%s%s│%s %s%-11s%s %s%s│%s    ", color, Bold, ColorReset, ColorWhite, ipPort, ColorReset, color, Bold, ColorReset))
		}
	} else {
		builder.WriteString(fmt.Sprintf("%s%s│%s %s%-11s%s %s%s│%s    ", ColorBlue, Bold, ColorReset, ColorWhite, "db:5432", ColorReset, ColorBlue, Bold, ColorReset))
	}

	if len(caches) > 0 {
		for _, cache := range caches {
			color := GetNodeColor(cache.Type)
			ipPort := fmt.Sprintf("%s:%d", cache.IP, cache.Port)
			ipPort = truncate(ipPort, 11)
			builder.WriteString(fmt.Sprintf("%s%s│%s %s%-11s%s %s%s│%s    ", color, Bold, ColorReset, ColorWhite, ipPort, ColorReset, color, Bold, ColorReset))
		}
	} else {
		builder.WriteString(fmt.Sprintf("%s%s│%s %s%-11s%s %s%s│%s    ", ColorLightBlue, Bold, ColorReset, ColorWhite, "cache:6379", ColorReset, ColorLightBlue, Bold, ColorReset))
	}

	builder.WriteString(strings.Repeat(" ", 80-10))
	builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))

	builder.WriteString(fmt.Sprintf("%s%s║%s          ", Bold, ColorDarkBlue, ColorReset))

	if len(databases) > 0 {
		for range databases {
			color := GetNodeColor(NodeTypeDatabase)
			builder.WriteString(fmt.Sprintf("%s%s└─────────────┘%s    ", color, Bold, ColorReset))
		}
	} else {
		builder.WriteString(fmt.Sprintf("%s%s└─────────────┘%s    ", ColorBlue, Bold, ColorReset))
	}

	if len(caches) > 0 {
		for range caches {
			color := GetNodeColor(NodeTypeCache)
			builder.WriteString(fmt.Sprintf("%s%s└─────────────┘%s    ", color, Bold, ColorReset))
		}
	} else {
		builder.WriteString(fmt.Sprintf("%s%s└─────────────┘%s    ", ColorLightBlue, Bold, ColorReset))
	}

	builder.WriteString(strings.Repeat(" ", 80-10))
	builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))

	return builder.String()
}

func renderConnectionLines(positions ...int) string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("%s%s║%s    ", Bold, ColorDarkBlue, ColorReset))
	for i := 0; i < 80; i++ {
		isPosition := false
		for _, pos := range positions {
			if i == pos {
				isPosition = true
				break
			}
		}
		if isPosition {
			builder.WriteString(fmt.Sprintf("%s%s│%s", ColorCyan, Bold, ColorReset))
		} else {
			builder.WriteString(" ")
		}
	}
	builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))

	return builder.String()
}

func getNodesByType(topology *Topology, nodeType NodeType) []*Node {
	nodes := topology.GetNodes()
	result := make([]*Node, 0)
	for _, node := range nodes {
		if node.Type == nodeType {
			result = append(result, node)
		}
	}
	return result
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func countNodeWidth(count int) int {
	return count*15 + (count-1)*8
}

func countRaftNodeWidth(count int) int {
	return count*19 + (count-1)*4
}

func countServiceRowWidth(count int) int {
	return count*15 + (count-1)*2
}

func RenderDataFlowAnimation(flows []*DataFlow) string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("\n%s%s╔══════════════════════════════════════════════════════════════════════════════╗%s\n", Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(fmt.Sprintf("%s%s║%s                    %s%sREAL-TIME DATA FLOW MONITOR%s                      %s%s║%s\n",
		Bold, ColorDarkBlue, ColorReset, Bold, ColorGreen, ColorReset, Bold, ColorDarkBlue, ColorReset))
	builder.WriteString(fmt.Sprintf("%s%s╠══════════════════════════════════════════════════════════════════════════════╣%s\n", Bold, ColorDarkBlue, ColorReset))

	if len(flows) == 0 {
		builder.WriteString(fmt.Sprintf("%s%s║%s                                                                                  %s%s║%s\n", Bold, ColorDarkBlue, ColorReset, Bold, ColorDarkBlue, ColorReset))
		builder.WriteString(fmt.Sprintf("%s%s║%s                          %s%sNo active data flows%s                              %s%s║%s\n",
			Bold, ColorDarkBlue, ColorReset, Bold, ColorYellow, ColorReset, Bold, ColorDarkBlue, ColorReset))
		builder.WriteString(fmt.Sprintf("%s%s║%s                                                                                  %s%s║%s\n", Bold, ColorDarkBlue, ColorReset, Bold, ColorDarkBlue, ColorReset))
	} else {
		maxShow := 10
		if len(flows) < maxShow {
			maxShow = len(flows)
		}
		recentFlows := flows[len(flows)-maxShow:]

		for i, flow := range recentFlows {
			direction := "→"
			flowColor := ColorCyan
			if flow.Status == "error" {
				flowColor = ColorRed
				direction = "✗"
			} else if flow.Status == "success" {
				flowColor = ColorGreen
				direction = "✓"
			}

			fromName := truncate(flow.From, 15)
			toName := truncate(flow.To, 15)
			sizeStr := formatSize(flow.Size)
			timeStr := flow.Timestamp.Format("15:04:05.000")

			builder.WriteString(fmt.Sprintf("%s%s║%s  ", Bold, ColorDarkBlue, ColorReset))
			builder.WriteString(fmt.Sprintf("%s%s[%2d]%s ", ColorWhite, Bold, i+1, ColorReset))
			builder.WriteString(fmt.Sprintf("%s%s%-15s%s ", ColorCyan, Bold, fromName, ColorReset))
			builder.WriteString(fmt.Sprintf("%s%s%s%s ", flowColor, Bold, direction, ColorReset))
			builder.WriteString(fmt.Sprintf("%s%s%-15s%s ", ColorGreen, Bold, toName, ColorReset))
			builder.WriteString(fmt.Sprintf("| %s%s%8s%s ", ColorYellow, Bold, sizeStr, ColorReset))
			builder.WriteString(fmt.Sprintf("| %s%s%s%s ", ColorLightBlue, Bold, timeStr, ColorReset))
			builder.WriteString(strings.Repeat(" ", 8))
			builder.WriteString(fmt.Sprintf("%s%s║%s\n", Bold, ColorDarkBlue, ColorReset))
		}
	}

	builder.WriteString(fmt.Sprintf("%s%s╚══════════════════════════════════════════════════════════════════════════════╝%s\n", Bold, ColorDarkBlue, ColorReset))

	return builder.String()
}

func formatSize(size int64) string {
	if size < 1024 {
		return fmt.Sprintf("%d B", size)
	} else if size < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(size)/1024)
	} else {
		return fmt.Sprintf("%.1f MB", float64(size)/(1024*1024))
	}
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
