package visual

import (
	"fmt"
	"strings"
)

type RenderStrategy interface {
	Name() string
	RenderLayer(ctx *RenderContext, layer *LayerView)
	RenderConnections(ctx *RenderContext, positions []int)
	RenderTitle(ctx *RenderContext, title, subtitle string, width int)
	RenderEmptyState(ctx *RenderContext, placeholder string, width int)
}

type IndustrialStyleStrategy struct {
	showConnections bool
}

func NewIndustrialStyleStrategy() *IndustrialStyleStrategy {
	return &IndustrialStyleStrategy{
		showConnections: true,
	}
}

func (s *IndustrialStyleStrategy) Name() string {
	return "industrial"
}

func (s *IndustrialStyleStrategy) RenderTitle(ctx *RenderContext, title, subtitle string, width int) {
	ctx.WriteMainTitle(title, subtitle, width)
}

func (s *IndustrialStyleStrategy) RenderLayer(ctx *RenderContext, layer *LayerView) {
	ctx.WriteTitle(layer.LayerName, ctx.config.CanvasWidth)

	if len(layer.Nodes) == 0 {
		s.RenderEmptyState(ctx, layer.Placeholder, ctx.config.CanvasWidth)
		return
	}

	boxRenderer := NewBoxRenderer(ctx)
	horizontalRenderer := NewHorizontalBoxRenderer(ctx)

	numNodes := len(layer.Nodes)
	maxPerRow := layer.MaxPerRow
	if maxPerRow <= 0 {
		maxPerRow = 4
	}

	rows := (numNodes + maxPerRow - 1) / maxPerRow

	for row := 0; row < rows; row++ {
		start := row * maxPerRow
		end := start + maxPerRow
		if end > numNodes {
			end = numNodes
		}

		rowNodes := layer.Nodes[start:end]

		styles := make([]BoxStyle, len(rowNodes))
		contents := make([]BoxContent, len(rowNodes))
		boxes := make([]BoxRenderer, len(rowNodes))

		for i, node := range rowNodes {
			boxes[i] = *NewBoxRenderer(ctx)

			styles[i] = BoxStyle{
				Width:       layer.BoxWidth,
				Height:      layer.BoxHeight,
				ShowBorder:  true,
				BorderColor: node.DisplayColor,
				BorderStyle: ctx.config.BorderStyle,
			}

			lines := make([]string, 0, 2)
			colors := make([]string, 0, 2)

			lines = append(lines, node.DisplayName)
			colors = append(colors, node.DisplayColor)

			displayIP := node.DisplayIP
			if node.ExtraInfo != "" {
				displayIP = fmt.Sprintf("%s %s", truncate(displayIP, 9), node.ExtraInfo)
			}
			lines = append(lines, displayIP)
			colors = append(colors, ctx.config.ColorTheme.Text)

			contents[i] = BoxContent{
				Lines:      lines,
				Colors:     colors,
				Status:     node.Status,
				ShowStatus: ctx.config.ShowStatus,
			}
		}

		group := HorizontalBoxGroup{
			Boxes:       boxes,
			Styles:      styles,
			Contents:    contents,
			Spacing:     layer.Spacing,
			LeftPadding: layer.LeftPadding,
		}

		horizontalRenderer.RenderGroup(group)

		if row < rows-1 {
			ctx.WriteEmptyLine(ctx.config.CanvasWidth)
		}
	}
}

func (s *IndustrialStyleStrategy) RenderConnections(ctx *RenderContext, positions []int) {
	if !s.showConnections || len(positions) == 0 {
		ctx.WriteEmptyLine(ctx.config.CanvasWidth)
		return
	}

	connectionRenderer := NewConnectionRenderer(ctx)
	connectionRenderer.RenderVerticalLine(positions, ctx.config.CanvasWidth)
}

func (s *IndustrialStyleStrategy) RenderEmptyState(ctx *RenderContext, placeholder string, width int) {
	if placeholder == "" {
		ctx.WriteEmptyLine(width)
		return
	}

	textRenderer := NewTextRenderer(ctx)
	textRenderer.RenderPlaceholder(placeholder, width, ctx.config.ColorTheme.Warning)
}

type MinimalStyleStrategy struct{}

func NewMinimalStyleStrategy() *MinimalStyleStrategy {
	return &MinimalStyleStrategy{}
}

func (s *MinimalStyleStrategy) Name() string {
	return "minimal"
}

func (s *MinimalStyleStrategy) RenderTitle(ctx *RenderContext, title, subtitle string, width int) {
	ctx.WriteBorderTop(width)
	ctx.WriteTextLine(title, width, AlignCenter)
	if subtitle != "" {
		ctx.WriteTextLine(subtitle, width, AlignCenter)
	}
	ctx.WriteBorderMiddle(width)
}

func (s *MinimalStyleStrategy) RenderLayer(ctx *RenderContext, layer *LayerView) {
	ctx.WriteTextLine("["+layer.LayerName+"]", ctx.config.CanvasWidth, AlignLeft)

	if len(layer.Nodes) == 0 {
		s.RenderEmptyState(ctx, layer.Placeholder, ctx.config.CanvasWidth)
		return
	}

	var names []string
	for _, node := range layer.Nodes {
		statusIndicator := "●"
		if node.StatusColor == ctx.config.ColorTheme.Error {
			statusIndicator = "○"
		}
		names = append(names, fmt.Sprintf("%s%s%s (%s)", node.DisplayColor, node.DisplayName, ColorReset, statusIndicator))
	}

	line := strings.Join(names, " → ")
	ctx.WriteTextLine("  "+line, ctx.config.CanvasWidth, AlignLeft)
}

func (s *MinimalStyleStrategy) RenderConnections(ctx *RenderContext, positions []int) {
	ctx.WriteEmptyLine(ctx.config.CanvasWidth)
}

func (s *MinimalStyleStrategy) RenderEmptyState(ctx *RenderContext, placeholder string, width int) {
	if placeholder == "" {
		ctx.WriteEmptyLine(width)
		return
	}
	ctx.WriteTextLine("  ("+placeholder+")", width, AlignLeft)
}

type DetailedStyleStrategy struct {
	IndustrialStyleStrategy
}

func NewDetailedStyleStrategy() *DetailedStyleStrategy {
	return &DetailedStyleStrategy{}
}

func (s *DetailedStyleStrategy) Name() string {
	return "detailed"
}

func (s *DetailedStyleStrategy) RenderLayer(ctx *RenderContext, layer *LayerView) {
	ctx.WriteTitle(layer.LayerName, ctx.config.CanvasWidth)

	if len(layer.Nodes) == 0 {
		s.RenderEmptyState(ctx, layer.Placeholder, ctx.config.CanvasWidth)
		return
	}

	for i, node := range layer.Nodes {
		if i > 0 {
			ctx.WriteEmptyLine(ctx.config.CanvasWidth)
		}

		ctx.WriteTextLine(fmt.Sprintf("  [%s] %s", node.ID, node.DisplayName), ctx.config.CanvasWidth, AlignLeft)
		ctx.WriteTextLine(fmt.Sprintf("    Status: %s%s%s", node.StatusColor, node.Status, ColorReset), ctx.config.CanvasWidth, AlignLeft)
		ctx.WriteTextLine(fmt.Sprintf("    Address: %s", node.DisplayIP), ctx.config.CanvasWidth, AlignLeft)

		if node.Metadata != nil && len(node.Metadata) > 0 {
			metaParts := make([]string, 0)
			for k, v := range node.Metadata {
				metaParts = append(metaParts, fmt.Sprintf("%s: %s", k, v))
			}
			ctx.WriteTextLine(fmt.Sprintf("    Metadata: %s", strings.Join(metaParts, ", ")), ctx.config.CanvasWidth, AlignLeft)
		}
	}
}

type TopologyRenderer struct {
	ctx      *RenderContext
	adapter  TopologyAdapter
	strategy RenderStrategy
}

func NewTopologyRenderer(config *RenderConfig) *TopologyRenderer {
	if config == nil {
		config = DefaultRenderConfig()
	}

	return &TopologyRenderer{
		ctx:      NewRenderContext(config),
		adapter:  NewStandardTopologyAdapter(config),
		strategy: NewIndustrialStyleStrategy(),
	}
}

func (r *TopologyRenderer) SetStrategy(strategy RenderStrategy) {
	r.strategy = strategy
}

func (r *TopologyRenderer) SetAdapter(adapter TopologyAdapter) {
	r.adapter = adapter
}

func (r *TopologyRenderer) Context() *RenderContext {
	return r.ctx
}

func (r *TopologyRenderer) Render(topology *Topology) string {
	r.ctx.Reset()

	view := r.adapter.Adapt(topology)

	r.strategy.RenderTitle(r.ctx, "MICROSERVICES ARCHITECTURE TOPOLOGY", "", view.CanvasWidth)

	numLayers := len(view.Layers)
	for i, layer := range view.Layers {
		r.ctx.WriteEmptyLine(view.CanvasWidth)
		r.strategy.RenderLayer(r.ctx, layer)

		if i < numLayers-1 && len(layer.ConnectionPositions) > 0 {
			r.ctx.WriteEmptyLine(view.CanvasWidth)
			r.strategy.RenderConnections(r.ctx, layer.ConnectionPositions)
		}
	}

	r.ctx.WriteEmptyLine(view.CanvasWidth)
	r.ctx.WriteBorderBottom(view.CanvasWidth)

	return r.ctx.String()
}

func (r *TopologyRenderer) RenderDataFlows(flows []*DataFlowView) string {
	r.ctx.Reset()

	width := r.ctx.config.CanvasWidth

	r.ctx.WriteLine("")
	r.strategy.RenderTitle(r.ctx, "REAL-TIME DATA FLOW MONITOR", "", width)
	r.ctx.WriteEmptyLine(width)

	if len(flows) == 0 {
		r.strategy.RenderEmptyState(r.ctx, "No active data flows", width)
		r.ctx.WriteEmptyLine(width)
		r.ctx.WriteBorderBottom(width)
		return r.ctx.String()
	}

	maxShow := 10
	if len(flows) < maxShow {
		maxShow = len(flows)
	}
	recentFlows := flows[len(flows)-maxShow:]

	for i, flow := range recentFlows {
		fromName := truncate(flow.FromName, 15)
		toName := truncate(flow.ToName, 15)

		line := fmt.Sprintf("  [%2d] %s%s%-15s%s %s%s%s%s %s%s%-15s%s | %s%s%8s%s | %s%s%s%s",
			i+1,
			r.ctx.config.ColorTheme.Client, Bold, fromName, ColorReset,
			flow.FlowColor, Bold, flow.Direction, ColorReset,
			r.ctx.config.ColorTheme.Service, Bold, toName, ColorReset,
			r.ctx.config.ColorTheme.Warning, Bold, flow.DisplaySize, ColorReset,
			r.ctx.config.ColorTheme.Highlight, Bold, flow.DisplayTime, ColorReset,
		)

		r.ctx.WriteTextLine(line, width, AlignLeft)
	}

	r.ctx.WriteEmptyLine(width)
	r.ctx.WriteBorderBottom(width)

	return r.ctx.String()
}

var defaultRenderer *TopologyRenderer

func init() {
	defaultRenderer = NewTopologyRenderer(nil)
}

func RenderTopologyWithConfig(topology *Topology, config *RenderConfig) string {
	renderer := NewTopologyRenderer(config)
	return renderer.Render(topology)
}

func RenderTopologyWithStrategy(topology *Topology, strategy RenderStrategy) string {
	renderer := NewTopologyRenderer(nil)
	renderer.SetStrategy(strategy)
	return renderer.Render(topology)
}

func RenderMinimalTopology(topology *Topology) string {
	return RenderTopologyWithStrategy(topology, NewMinimalStyleStrategy())
}

func RenderDetailedTopology(topology *Topology) string {
	return RenderTopologyWithStrategy(topology, NewDetailedStyleStrategy())
}
