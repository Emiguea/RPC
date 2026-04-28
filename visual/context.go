package visual

import (
	"strings"
)

const (
	DefaultCanvasWidth = 80
	DefaultBorderStyle = "single"
)

type ColorTheme struct {
	Border      string
	Title       string
	Client      string
	Gateway     string
	Registry    string
	Service     string
	Database    string
	Cache       string
	Healthy     string
	Warning     string
	Error       string
	Text        string
	Connection  string
	Highlight   string
}

type BorderStyle struct {
	TopLeft     string
	TopRight    string
	BottomLeft  string
	BottomRight string
	Horizontal  string
	Vertical    string
	TopTee      string
	BottomTee   string
	LeftTee     string
	RightTee    string
	Cross       string
}

type Alignment int

const (
	AlignLeft Alignment = iota
	AlignCenter
	AlignRight
)

var (
	IndustrialTheme = ColorTheme{
		Border:     ColorDarkBlue,
		Title:      ColorCyan,
		Client:     ColorCyan,
		Gateway:    ColorYellow,
		Registry:   ColorOrange,
		Service:    ColorGreen,
		Database:   ColorBlue,
		Cache:      ColorLightBlue,
		Healthy:    ColorGreen,
		Warning:    ColorYellow,
		Error:      ColorRed,
		Text:       ColorWhite,
		Connection: ColorCyan,
		Highlight:  ColorLightBlue,
	}

	SingleBorder = BorderStyle{
		TopLeft:     "┌",
		TopRight:    "┐",
		BottomLeft:  "└",
		BottomRight: "┘",
		Horizontal:  "─",
		Vertical:    "│",
		TopTee:      "┬",
		BottomTee:   "┴",
		LeftTee:     "├",
		RightTee:    "┤",
		Cross:       "┼",
	}

	DoubleBorder = BorderStyle{
		TopLeft:     "╔",
		TopRight:    "╗",
		BottomLeft:  "╚",
		BottomRight: "╝",
		Horizontal:  "═",
		Vertical:    "║",
		TopTee:      "╦",
		BottomTee:   "╩",
		LeftTee:     "╠",
		RightTee:    "╣",
		Cross:       "╬",
	}

	RoundedBorder = BorderStyle{
		TopLeft:     "╭",
		TopRight:    "╮",
		BottomLeft:  "╰",
		BottomRight: "╯",
		Horizontal:  "─",
		Vertical:    "│",
		TopTee:      "┬",
		BottomTee:   "┴",
		LeftTee:     "├",
		RightTee:    "┤",
		Cross:       "┼",
	}
)

type RenderConfig struct {
	CanvasWidth  int
	BorderStyle  BorderStyle
	ColorTheme   ColorTheme
	UseColors    bool
	UseBold      bool
	ShowStatus   bool
	ShowMetadata bool
}

func DefaultRenderConfig() *RenderConfig {
	return &RenderConfig{
		CanvasWidth:  DefaultCanvasWidth,
		BorderStyle:  SingleBorder,
		ColorTheme:   IndustrialTheme,
		UseColors:    true,
		UseBold:      true,
		ShowStatus:   true,
		ShowMetadata: true,
	}
}

type RenderContext struct {
	config *RenderConfig
	buffer *strings.Builder
}

func NewRenderContext(config *RenderConfig) *RenderContext {
	if config == nil {
		config = DefaultRenderConfig()
	}
	return &RenderContext{
		config: config,
		buffer: &strings.Builder{},
	}
}

func (ctx *RenderContext) Config() *RenderConfig {
	return ctx.config
}

func (ctx *RenderContext) Buffer() *strings.Builder {
	return ctx.buffer
}

func (ctx *RenderContext) Reset() {
	ctx.buffer.Reset()
}

func (ctx *RenderContext) String() string {
	return ctx.buffer.String()
}

func (ctx *RenderContext) Write(s string) {
	ctx.buffer.WriteString(s)
}

func (ctx *RenderContext) WriteLine(s string) {
	ctx.buffer.WriteString(s)
	ctx.buffer.WriteString("\n")
}

func (ctx *RenderContext) WriteColor(color string, s string) {
	if ctx.config.UseColors && color != "" {
		ctx.buffer.WriteString(color)
	}
	ctx.buffer.WriteString(s)
	if ctx.config.UseColors && color != "" {
		ctx.buffer.WriteString(ColorReset)
	}
}

func (ctx *RenderContext) WriteBold(s string) {
	if ctx.config.UseBold {
		ctx.buffer.WriteString(Bold)
	}
	ctx.buffer.WriteString(s)
	if ctx.config.UseBold {
		ctx.buffer.WriteString(ColorReset)
	}
}

func (ctx *RenderContext) WriteColorBold(color string, s string) {
	if ctx.config.UseColors && color != "" {
		ctx.buffer.WriteString(color)
	}
	if ctx.config.UseBold {
		ctx.buffer.WriteString(Bold)
	}
	ctx.buffer.WriteString(s)
	if ctx.config.UseBold || ctx.config.UseColors {
		ctx.buffer.WriteString(ColorReset)
	}
}

func (ctx *RenderContext) GetNodeColor(nodeType NodeType) string {
	switch nodeType {
	case NodeTypeClient:
		return ctx.config.ColorTheme.Client
	case NodeTypeGateway:
		return ctx.config.ColorTheme.Gateway
	case NodeTypeRegistry:
		return ctx.config.ColorTheme.Registry
	case NodeTypeService:
		return ctx.config.ColorTheme.Service
	case NodeTypeDatabase:
		return ctx.config.ColorTheme.Database
	case NodeTypeCache:
		return ctx.config.ColorTheme.Cache
	default:
		return ctx.config.ColorTheme.Text
	}
}

func (ctx *RenderContext) GetStatusColor(status string) string {
	switch strings.ToLower(status) {
	case "healthy", "active", "connected":
		return ctx.config.ColorTheme.Healthy
	case "warning", "degraded":
		return ctx.config.ColorTheme.Warning
	case "error", "failed", "disconnected":
		return ctx.config.ColorTheme.Error
	default:
		return ctx.config.ColorTheme.Text
	}
}

func (ctx *RenderContext) WriteBorderTop(width int) {
	style := ctx.config.BorderStyle
	ctx.WriteColorBold(ctx.config.ColorTheme.Border, style.TopLeft)
	ctx.WriteColorBold(ctx.config.ColorTheme.Border, strings.Repeat(style.Horizontal, width-2))
	ctx.WriteColorBold(ctx.config.ColorTheme.Border, style.TopRight)
	ctx.WriteLine("")
}

func (ctx *RenderContext) WriteBorderBottom(width int) {
	style := ctx.config.BorderStyle
	ctx.WriteColorBold(ctx.config.ColorTheme.Border, style.BottomLeft)
	ctx.WriteColorBold(ctx.config.ColorTheme.Border, strings.Repeat(style.Horizontal, width-2))
	ctx.WriteColorBold(ctx.config.ColorTheme.Border, style.BottomRight)
	ctx.WriteLine("")
}

func (ctx *RenderContext) WriteBorderMiddle(width int) {
	style := ctx.config.BorderStyle
	ctx.WriteColorBold(ctx.config.ColorTheme.Border, style.LeftTee)
	ctx.WriteColorBold(ctx.config.ColorTheme.Border, strings.Repeat(style.Horizontal, width-2))
	ctx.WriteColorBold(ctx.config.ColorTheme.Border, style.RightTee)
	ctx.WriteLine("")
}

func (ctx *RenderContext) WriteEmptyLine(width int) {
	style := ctx.config.BorderStyle
	ctx.WriteColorBold(ctx.config.ColorTheme.Border, style.Vertical)
	ctx.Write(strings.Repeat(" ", width-2))
	ctx.WriteColorBold(ctx.config.ColorTheme.Border, style.Vertical)
	ctx.WriteLine("")
}

func (ctx *RenderContext) WriteTextLine(text string, width int, alignment Alignment) {
	style := ctx.config.BorderStyle
	availableWidth := width - 2

	var paddedText string
	switch alignment {
	case AlignCenter:
		paddedText = padCenter(text, availableWidth)
	case AlignRight:
		paddedText = padRight(text, availableWidth)
	default:
		paddedText = padLeft(text, availableWidth)
	}

	ctx.WriteColorBold(ctx.config.ColorTheme.Border, style.Vertical)
	ctx.Write(paddedText)
	ctx.WriteColorBold(ctx.config.ColorTheme.Border, style.Vertical)
	ctx.WriteLine("")
}

func (ctx *RenderContext) WriteTitle(title string, width int) {
	ctx.WriteTextLine("", width, AlignLeft)
	ctx.WriteColorBold(ctx.config.ColorTheme.Border, ctx.config.BorderStyle.Vertical)
	ctx.Write("  ")
	ctx.WriteColorBold(ctx.config.ColorTheme.Title, "["+title+"]")
	ctx.Write(strings.Repeat(" ", width-4-len("["+title+"]")))
	ctx.WriteColorBold(ctx.config.ColorTheme.Border, ctx.config.BorderStyle.Vertical)
	ctx.WriteLine("")
	ctx.WriteTextLine("", width, AlignLeft)
}

func (ctx *RenderContext) WriteMainTitle(title string, subtitle string, width int) {
	ctx.WriteBorderTop(width)

	if subtitle != "" {
		ctx.WriteColorBold(ctx.config.ColorTheme.Border, ctx.config.BorderStyle.Vertical)
		ctx.Write(strings.Repeat(" ", (width-2-len(title))/2))
		ctx.WriteColorBold(ctx.config.ColorTheme.Title, title)
		ctx.Write(strings.Repeat(" ", (width-1-len(title))/2))
		ctx.WriteColorBold(ctx.config.ColorTheme.Border, ctx.config.BorderStyle.Vertical)
		ctx.WriteLine("")

		ctx.WriteColorBold(ctx.config.ColorTheme.Border, ctx.config.BorderStyle.Vertical)
		ctx.Write(strings.Repeat(" ", (width-2-len(subtitle))/2))
		ctx.WriteColor(ctx.config.ColorTheme.Text, subtitle)
		ctx.Write(strings.Repeat(" ", (width-1-len(subtitle))/2))
		ctx.WriteColorBold(ctx.config.ColorTheme.Border, ctx.config.BorderStyle.Vertical)
		ctx.WriteLine("")
	} else {
		ctx.WriteColorBold(ctx.config.ColorTheme.Border, ctx.config.BorderStyle.Vertical)
		ctx.Write(strings.Repeat(" ", (width-2-len(title))/2))
		ctx.WriteColorBold(ctx.config.ColorTheme.Title, title)
		ctx.Write(strings.Repeat(" ", (width-1-len(title))/2))
		ctx.WriteColorBold(ctx.config.ColorTheme.Border, ctx.config.BorderStyle.Vertical)
		ctx.WriteLine("")
	}

	ctx.WriteBorderMiddle(width)
}

func padLeft(s string, width int) string {
	if len(s) >= width {
		return s[:width]
	}
	return s + strings.Repeat(" ", width-len(s))
}

func padRight(s string, width int) string {
	if len(s) >= width {
		return s[:width]
	}
	return strings.Repeat(" ", width-len(s)) + s
}

func padCenter(s string, width int) string {
	if len(s) >= width {
		return s[:width]
	}
	leftPad := (width - len(s)) / 2
	rightPad := width - len(s) - leftPad
	return strings.Repeat(" ", leftPad) + s + strings.Repeat(" ", rightPad)
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return strings.Repeat(".", maxLen)
	}
	return s[:maxLen-3] + "..."
}
