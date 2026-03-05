package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/8tp/netmap/internal/models"
)

func RenderTopology(hosts []*models.Host, selectedIP string, width, height int, active bool, scrollOffset int) (string, int) {
	// Filter to only online hosts with a MAC (actually discovered, not phantom)
	var visible []*models.Host
	for _, h := range hosts {
		if h.Status == models.StatusOnline && h.MAC != "" {
			visible = append(visible, h)
		}
	}

	if len(visible) == 0 {
		content := SubtleStyle.Render("  No hosts discovered yet...")
		return panelWithTitle("Network Topology", content, width, height, active), 0
	}

	var gateway *models.Host
	var others []*models.Host

	for _, h := range visible {
		if h.IsGateway {
			gateway = h
		} else {
			others = append(others, h)
		}
	}

	var lines []string

	// Render gateway at top
	if gateway != nil {
		gwBox := renderNode(gateway, selectedIP)
		gwLines := strings.Split(gwBox, "\n")
		for _, l := range gwLines {
			pad := (width - 4 - lipgloss.Width(l)) / 2
			if pad < 0 {
				pad = 0
			}
			lines = append(lines, strings.Repeat(" ", pad)+l)
		}
		center := (width - 4) / 2
		if center < 0 {
			center = 0
		}
		lines = append(lines, strings.Repeat(" ", center)+"│")
	}

	// Arrange hosts in rows
	nodeWidth := 12
	maxPerRow := (width - 6) / (nodeWidth + 2)
	if maxPerRow < 1 {
		maxPerRow = 1
	}

	for rowStart := 0; rowStart < len(others); rowStart += maxPerRow {
		rowEnd := rowStart + maxPerRow
		if rowEnd > len(others) {
			rowEnd = len(others)
		}
		row := others[rowStart:rowEnd]

		if gateway != nil || rowStart > 0 {
			connLine := buildConnectorLine(len(row), nodeWidth, width-4)
			lines = append(lines, connLine)
		}

		nodeBoxes := make([]string, len(row))
		maxNodeHeight := 0
		for i, h := range row {
			nodeBoxes[i] = renderNode(h, selectedIP)
			nh := strings.Count(nodeBoxes[i], "\n") + 1
			if nh > maxNodeHeight {
				maxNodeHeight = nh
			}
		}

		nodeLines := make([][]string, len(row))
		for i, box := range nodeBoxes {
			nodeLines[i] = strings.Split(box, "\n")
			for len(nodeLines[i]) < maxNodeHeight {
				nodeLines[i] = append(nodeLines[i], strings.Repeat(" ", nodeWidth))
			}
		}

		for lineIdx := 0; lineIdx < maxNodeHeight; lineIdx++ {
			var combined string
			for i := range row {
				part := nodeLines[i][lineIdx]
				partWidth := lipgloss.Width(part)
				if partWidth < nodeWidth {
					part += strings.Repeat(" ", nodeWidth-partWidth)
				}
				combined += part + "  "
			}
			totalWidth := lipgloss.Width(combined)
			pad := (width - 4 - totalWidth) / 2
			if pad < 0 {
				pad = 0
			}
			lines = append(lines, strings.Repeat(" ", pad)+combined)
		}
	}

	// Legend
	lines = append(lines, "")
	legend := fmt.Sprintf("  %s Gateway  %s You  %s Host  %s Offline",
		GatewayStyle.Render("*"),
		LocalStyle.Render("@"),
		OnlineStyle.Render("o"),
		OfflineStyle.Render("-"),
	)
	lines = append(lines, legend)

	// Host count summary
	lines = append(lines, SubtleStyle.Render(fmt.Sprintf("  %d hosts visible", len(visible))))

	// Apply scroll offset
	maxLines := height - 3
	if maxLines < 1 {
		maxLines = 1
	}
	totalLines := len(lines)

	// Clamp scroll offset
	maxScroll := totalLines - maxLines
	if maxScroll < 0 {
		maxScroll = 0
	}
	if scrollOffset > maxScroll {
		scrollOffset = maxScroll
	}
	if scrollOffset < 0 {
		scrollOffset = 0
	}

	// Slice visible window
	endLine := scrollOffset + maxLines
	if endLine > totalLines {
		endLine = totalLines
	}
	if scrollOffset < totalLines {
		lines = lines[scrollOffset:endLine]
	}

	// Add scroll indicators
	if scrollOffset > 0 {
		lines[0] = SubtleStyle.Render("  ▲ scroll up")
	}
	if endLine < totalLines {
		lines[len(lines)-1] = SubtleStyle.Render("  ▼ scroll down")
	}

	content := strings.Join(lines, "\n")
	return panelWithTitle("Network Topology", content, width, height, active), scrollOffset
}

func renderNode(h *models.Host, selectedIP string) string {
	parts := strings.Split(h.IP, ".")
	shortIP := "." + parts[len(parts)-1]

	label := h.Hostname
	if label == "" {
		label = h.DeviceType
	}
	if label == "" {
		label = h.Vendor
	}
	if len(label) > 8 {
		label = label[:8]
	}
	if label == "" {
		label = "Device"
	}

	marker := ""
	if h.IsGateway {
		marker = " *"
	} else if h.IsLocal {
		marker = " @"
	}

	var color lipgloss.Color
	if h.IsGateway {
		color = ColorGateway
	} else if h.IsLocal {
		color = ColorLocalHost
	} else if h.Status == models.StatusOnline {
		color = ColorOnline
		if h.LatencyMs > 50 {
			color = ColorHighLat
		}
	} else {
		color = ColorOffline
	}
	if h.IP == selectedIP {
		color = ColorSelected
	}

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(color).
		Width(8).
		Align(lipgloss.Center)

	content := shortIP + marker + "\n" + label
	return boxStyle.Render(content)
}

func centerPad(s string, w int) string {
	if len(s) >= w {
		return s[:w]
	}
	left := (w - len(s)) / 2
	right := w - len(s) - left
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", right)
}

func buildConnectorLine(nodeCount, nodeWidth, totalWidth int) string {
	if nodeCount <= 0 {
		return ""
	}
	if nodeCount == 1 {
		center := totalWidth / 2
		if center < 0 {
			center = 0
		}
		return strings.Repeat(" ", center) + "│"
	}

	segWidth := nodeWidth + 2
	lineWidth := segWidth * nodeCount
	pad := (totalWidth - lineWidth) / 2
	if pad < 0 {
		pad = 0
	}

	var sb strings.Builder
	sb.WriteString(strings.Repeat(" ", pad))

	halfSeg := segWidth / 2
	sb.WriteString(strings.Repeat(" ", halfSeg))
	sb.WriteString("┌")

	for i := 1; i < nodeCount; i++ {
		dashCount := segWidth - 1
		if dashCount < 1 {
			dashCount = 1
		}
		sb.WriteString(strings.Repeat("─", dashCount))
		if i < nodeCount-1 {
			sb.WriteString("┬")
		}
	}
	sb.WriteString("┐")

	return sb.String()
}

func panelFor(title string, width, height int, active bool) lipgloss.Style {
	style := PanelStyle
	if active {
		style = ActivePanelStyle
	}
	return style.
		Width(width - 2).
		Height(height - 2)
}

func panelWithTitle(title string, content string, width, height int, active bool) string {
	style := panelFor(title, width, height, active)
	titleLine := lipgloss.NewStyle().Bold(true).Foreground(ColorTitle).Render(title)
	return style.Render(titleLine + "\n" + content)
}
