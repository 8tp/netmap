package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/8tp/netmap/internal/models"
)

func RenderDetail(host *models.Host, width, height int, active bool) string {
	if host == nil {
		content := SubtleStyle.Render("  Select a host to view details")
		return panelWithTitle("Host Detail", content, width, height, active)
	}

	var lines []string

	// IP
	ipStyle := OnlineStyle
	if host.IsLocal {
		ipStyle = LocalStyle
	} else if host.IsGateway {
		ipStyle = GatewayStyle
	}
	lines = append(lines, fmt.Sprintf(" %s %s", "▸", ipStyle.Render(host.IP)))

	// Hostname
	if host.Hostname != "" {
		lines = append(lines, fmt.Sprintf("   %s", host.Hostname))
	}

	// Device type
	if host.DeviceType != "" {
		lines = append(lines, fmt.Sprintf("   %s", SubtleStyle.Render(host.DeviceType)))
	}

	// MAC
	if host.MAC != "" {
		lines = append(lines, fmt.Sprintf("   MAC: %s", host.MAC))
	}

	// Vendor
	if host.Vendor != "" {
		lines = append(lines, fmt.Sprintf("   Vendor: %s", host.Vendor))
	}

	// Latency
	if host.LatencyMs > 0 {
		latStr := fmt.Sprintf("%.1fms", host.LatencyMs)
		latStyle := OnlineStyle
		if host.LatencyMs > 50 {
			latStyle = HighLatStyle
		}
		lines = append(lines, fmt.Sprintf("   Latency: %s", latStyle.Render(latStr)))
	}

	// Status
	statusDot := OnlineStyle.Render("●")
	statusText := "Online"
	if host.Status == models.StatusOffline {
		statusDot = OfflineStyle.Render("○")
		statusText = "Offline"
	}
	lines = append(lines, fmt.Sprintf("   Status: %s %s", statusDot, statusText))

	// Sparkline
	if len(host.LatencyHistory) > 1 {
		lines = append(lines, "")
		lines = append(lines, "   Latency: "+renderSparkline(host.LatencyHistory))
	}

	// Open ports
	openPorts := host.OpenPorts()
	if len(openPorts) > 0 {
		lines = append(lines, "")
		lines = append(lines, "   Open Ports:")
		for _, p := range openPorts {
			lines = append(lines, fmt.Sprintf("   %s  %s",
				PortStyle.Render(fmt.Sprintf("%-5d", p.Number)),
				p.Service))
		}
	}

	// Timestamps
	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("   First seen: %s",
		SubtleStyle.Render(host.FirstSeen.Format("15:04"))))
	lines = append(lines, fmt.Sprintf("   Last seen:  %s",
		SubtleStyle.Render(host.LastSeen.Format("15:04"))))

	content := strings.Join(lines, "\n")

	// Trim to fit
	contentLines := strings.Split(content, "\n")
	maxLines := height - 3
	if maxLines < 1 {
		maxLines = 1
	}
	if len(contentLines) > maxLines {
		contentLines = contentLines[:maxLines]
	}
	content = strings.Join(contentLines, "\n")

	return panelWithTitle("Host Detail", content, width, height, active)
}

func renderSparkline(values []float64) string {
	if len(values) == 0 {
		return ""
	}
	blocks := []rune("▁▂▃▄▅▆▇█")
	min, max := values[0], values[0]
	for _, v := range values {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	spread := max - min
	if spread == 0 {
		spread = 1
	}

	var sb strings.Builder
	for _, v := range values {
		idx := int((v - min) / spread * float64(len(blocks)-1))
		if idx >= len(blocks) {
			idx = len(blocks) - 1
		}
		sb.WriteRune(blocks[idx])
	}
	return lipgloss.NewStyle().Foreground(ColorOnline).Render(sb.String())
}
