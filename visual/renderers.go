package visual

import (
	"fmt"
	"strings"
)

type BoxStyle struct {
	Width        int
	Height       int
	BorderColor  string
	FillColor    string
	ShowBorder   bool
	BorderStyle  BorderStyle
}

type BoxContent struct {
	Lines      []string
	Colors     []string
	Alignment  Alignment
	ShowStatus bool
	Status     string
}

func DefaultBoxStyle(width int) BoxStyle {
	return BoxStyle{
		Width:       width,
		Height:      4,
		ShowBorder:  true,
		BorderStyle: SingleBorder,
	}
}

type BoxRenderer struct {
	ctx *RenderContext
}

func NewBoxRenderer(ctx *RenderContext) *BoxRenderer {
	return &BoxRenderer{ctx: ctx}
}

func (br *BoxRenderer) RenderTop(style BoxStyle) {
	if !style.ShowBorder {
		return
	}

	borderColor := style.BorderColor
	if borderColor == "" {
		borderColor = br.ctx.config.ColorTheme.Border
	}

	s := style.BorderStyle
	br.ctx.WriteColorBold(borderColor, s.TopLeft)
	br.ctx.WriteColorBold(borderColor, strings.Repeat(s.Horizontal, style.Width-2))
	br.ctx.WriteColorBold(borderColor, s.TopRight)
}

func (br *BoxRenderer) RenderBottom(style BoxStyle) {
	if !style.ShowBorder {
		return
	}

	borderColor := style.BorderColor
	if borderColor == "" {
		borderColor = br.ctx.config.ColorTheme.Border
	}

	s := style.BorderStyle
	br.ctx.WriteColorBold(borderColor, s.BottomLeft)
	br.ctx.WriteColorBold(borderColor, strings.Repeat(s.Horizontal, style.Width-2))
	br.ctx.WriteColorBold(borderColor, s.BottomRight)
}

func (br *BoxRenderer) RenderContentLine(style BoxStyle, content string, contentColor string, status string) {
	borderColor := style.BorderColor
	if borderColor == "" {
		borderColor = br.ctx.config.ColorTheme.Border
	}

	s := style.BorderStyle
	availableWidth := style.Width - 4

	if br.ctx.config.ShowStatus && status != "" {
		availableWidth -= 2
	}

	truncatedContent := truncate(content, availableWidth)
	paddedContent := padLeft(truncatedContent, availableWidth)

	br.ctx.WriteColorBold(borderColor, s.Vertical)
	br.ctx.Write(" ")

	if contentColor != "" {
		br.ctx.WriteColorBold(contentColor, paddedContent)
	} else {
		br.ctx.Write(paddedContent)
	}

	br.ctx.Write(" ")

	if br.ctx.config.ShowStatus && status != "" {
		statusColor := br.ctx.GetStatusColor(status)
		br.ctx.WriteColor(statusColor, "●")
	} else if br.ctx.config.ShowStatus {
		br.ctx.Write(" ")
	}

	br.ctx.WriteColorBold(borderColor, s.Vertical)
}

func (br *BoxRenderer) RenderBox(style BoxStyle, content BoxContent) {
	br.RenderTop(style)
	br.ctx.WriteLine("")

	numLines := len(content.Lines)
	for i := 0; i < style.Height-2; i++ {
		var line string
		var color string
		var status string

		if i < numLines {
			line = content.Lines[i]
			if i < len(content.Colors) {
				color = content.Colors[i]
			}
			if i == 0 && br.ctx.config.ShowStatus {
				status = content.Status
			}
		} else {
			line = ""
		}

		br.RenderContentLine(style, line, color, status)
		br.ctx.WriteLine("")
	}

	br.RenderBottom(style)
}

type HorizontalBoxGroup struct {
	Boxes       []BoxRenderer
	Styles      []BoxStyle
	Contents    []BoxContent
	Spacing     int
	LeftPadding int
}

type HorizontalBoxRenderer struct {
	ctx *RenderContext
}

func NewHorizontalBoxRenderer(ctx *RenderContext) *HorizontalBoxRenderer {
	return &HorizontalBoxRenderer{ctx: ctx}
}

func (hbr *HorizontalBoxRenderer) RenderGroup(group HorizontalBoxGroup) {
	if len(group.Boxes) == 0 {
		return
	}

	numBoxes := len(group.Boxes)
	maxHeight := 0
	for _, style := range group.Styles {
		if style.Height > maxHeight {
			maxHeight = style.Height
		}
	}

	hbr.ctx.Write(strings.Repeat(" ", group.LeftPadding))
	for i, box := range group.Boxes {
		if i > 0 {
			hbr.ctx.Write(strings.Repeat(" ", group.Spacing))
		}
		box.RenderTop(group.Styles[i])
	}
	hbr.ctx.WriteLine("")

	for lineIdx := 1; lineIdx < maxHeight-1; lineIdx++ {
		hbr.ctx.Write(strings.Repeat(" ", group.LeftPadding))
		for i, box := range group.Boxes {
			if i > 0 {
				hbr.ctx.Write(strings.Repeat(" ", group.Spacing))
			}

			var line string
			var color string
			var status string

			contentIdx := lineIdx - 1
			if contentIdx < len(group.Contents[i].Lines) {
				line = group.Contents[i].Lines[contentIdx]
				if contentIdx < len(group.Contents[i].Colors) {
					color = group.Contents[i].Colors[contentIdx]
				}
				if contentIdx == 0 && hbr.ctx.config.ShowStatus {
					status = group.Contents[i].Status
				}
			}

			box.RenderContentLine(group.Styles[i], line, color, status)
		}
		hbr.ctx.WriteLine("")
	}

	hbr.ctx.Write(strings.Repeat(" ", group.LeftPadding))
	for i, box := range group.Boxes {
		if i > 0 {
			hbr.ctx.Write(strings.Repeat(" ", group.Spacing))
		}
		box.RenderBottom(group.Styles[i])
	}
	hbr.ctx.WriteLine("")
}

type ConnectionRenderer struct {
	ctx *RenderContext
}

func NewConnectionRenderer(ctx *RenderContext) *ConnectionRenderer {
	return &ConnectionRenderer{ctx: ctx}
}

func (cr *ConnectionRenderer) RenderVerticalLine(positions []int, canvasWidth int) {
	style := cr.ctx.config.BorderStyle
	lineColor := cr.ctx.config.ColorTheme.Connection

	cr.ctx.WriteColorBold(cr.ctx.config.ColorTheme.Border, style.Vertical)
	cr.ctx.Write("    ")

	for i := 0; i < canvasWidth-6; i++ {
		isPosition := false
		for _, pos := range positions {
			if i == pos {
				isPosition = true
				break
			}
		}
		if isPosition {
			cr.ctx.WriteColorBold(lineColor, "│")
		} else {
			cr.ctx.Write(" ")
		}
	}

	cr.ctx.WriteColorBold(cr.ctx.config.ColorTheme.Border, style.Vertical)
	cr.ctx.WriteLine("")
}

func (cr *ConnectionRenderer) RenderConnectionPath(fromX, fromY, toX, toY int) {
}

type TextRenderer struct {
	ctx *RenderContext
}

func NewTextRenderer(ctx *RenderContext) *TextRenderer {
	return &TextRenderer{ctx: ctx}
}

func (tr *TextRenderer) RenderCentered(text string, width int, color string) {
	style := tr.ctx.config.BorderStyle
	availableWidth := width - 2

	paddedText := padCenter(text, availableWidth)

	tr.ctx.WriteColorBold(tr.ctx.config.ColorTheme.Border, style.Vertical)
	if color != "" {
		tr.ctx.WriteColorBold(color, paddedText)
	} else {
		tr.ctx.Write(paddedText)
	}
	tr.ctx.WriteColorBold(tr.ctx.config.ColorTheme.Border, style.Vertical)
	tr.ctx.WriteLine("")
}

func (tr *TextRenderer) RenderLeftAligned(text string, width int, color string) {
	style := tr.ctx.config.BorderStyle
	availableWidth := width - 2

	paddedText := padLeft(text, availableWidth)

	tr.ctx.WriteColorBold(tr.ctx.config.ColorTheme.Border, style.Vertical)
	tr.ctx.Write("  ")
	if color != "" {
		tr.ctx.WriteColorBold(color, text)
	} else {
		tr.ctx.Write(text)
	}
	tr.ctx.Write(strings.Repeat(" ", availableWidth-2-len(text)))
	tr.ctx.WriteColorBold(tr.ctx.config.ColorTheme.Border, style.Vertical)
	tr.ctx.WriteLine("")
}

func (tr *TextRenderer) RenderPlaceholder(text string, width int, color string) {
	tr.ctx.WriteColorBold(tr.ctx.config.ColorTheme.Border, tr.ctx.config.BorderStyle.Vertical)
	tr.ctx.Write("    ")
	if color != "" {
		tr.ctx.WriteColor(color, "("+text+")")
	} else {
		tr.ctx.Write("(" + text + ")")
	}
	tr.ctx.Write(strings.Repeat(" ", width-6-len("("+text+")")))
	tr.ctx.WriteColorBold(tr.ctx.config.ColorTheme.Border, tr.ctx.config.BorderStyle.Vertical)
	tr.ctx.WriteLine("")
}

type LayoutCalculator struct {
	canvasWidth int
}

func NewLayoutCalculator(canvasWidth int) *LayoutCalculator {
	return &LayoutCalculator{canvasWidth: canvasWidth}
}

func (lc *LayoutCalculator) CalculateHorizontalBoxLayout(numBoxes int, boxWidth, minSpacing int) (int, []int) {
	totalBoxWidth := numBoxes * boxWidth
	totalSpacing := (numBoxes - 1) * minSpacing
	totalRequired := totalBoxWidth + totalSpacing + 8

	if totalRequired <= lc.canvasWidth {
		extraSpace := lc.canvasWidth - totalRequired
		leftPadding := 4 + extraSpace/2
		return leftPadding, make([]int, numBoxes)
	}

	reducedSpacing := minSpacing
	for totalRequired > lc.canvasWidth && reducedSpacing > 0 {
		reducedSpacing--
		totalSpacing = (numBoxes - 1) * reducedSpacing
		totalRequired = totalBoxWidth + totalSpacing + 8
	}

	if totalRequired <= lc.canvasWidth {
		extraSpace := lc.canvasWidth - totalRequired
		leftPadding := 4 + extraSpace/2
		return leftPadding, make([]int, numBoxes)
	}

	return 4, make([]int, numBoxes)
}

func (lc *LayoutCalculator) CalculateMultiRowLayout(numItems int, itemsPerRow int, itemWidth, spacing int) []int {
	rows := (numItems + itemsPerRow - 1) / itemsPerRow
	rowCounts := make([]int, rows)

	for i := 0; i < numItems; i++ {
		row := i / itemsPerRow
		rowCounts[row]++
	}

	return rowCounts
}

func (lc *LayoutCalculator) CalculateConnectionPositions(numConnections int, startPos int) []int {
	positions := make([]int, numConnections)
	for i := 0; i < numConnections; i++ {
		positions[i] = startPos + i*4
	}
	return positions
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
