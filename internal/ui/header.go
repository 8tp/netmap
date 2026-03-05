package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/8tp/netmap/internal/models"
)

func RenderHeader(state *models.ScanState, width int, countdown int) string {
	state.RLock()
	defer state.RUnlock()

	iface := state.Interface
	subnet := state.Subnet
	localIP := state.LocalIP
	gateway := state.Gateway
	hostCount := len(state.Hosts)
	totalHosts := state.TotalHosts
	isScanning := state.IsScanning
	phase := state.Phase
	progress := state.Progress
	isRoot := state.IsRoot

	left := fmt.Sprintf("  Interface: %s", lipgloss.NewStyle().Bold(true).Render(iface))
	mid := fmt.Sprintf("Subnet: %s", lipgloss.NewStyle().Bold(true).Render(subnet))
	right := fmt.Sprintf("Hosts: %s",
		lipgloss.NewStyle().Bold(true).Render(fmt.Sprintf("%d/%d", hostCount, totalHosts)))

	row1 := fmt.Sprintf("%s  │  %s  │  %s", left, mid, right)

	left2 := fmt.Sprintf("  Local IP: %s", LocalStyle.Render(localIP))
	mid2 := fmt.Sprintf("Gateway: %s", GatewayStyle.Render(gateway))

	var right2 string
	if isScanning {
		bar := renderProgressBar(progress, 20)
		right2 = fmt.Sprintf("%s %s", phase, bar)
	} else {
		if countdown > 0 {
			right2 = fmt.Sprintf("Next scan: %ds", countdown)
		} else {
			right2 = phase
		}
	}

	row2 := fmt.Sprintf("%s  │  %s  │  %s", left2, mid2, right2)

	content := row1 + "\n" + row2

	if !isRoot {
		warning := ErrorStyle.Render("  ⚠ Limited mode (run with sudo for full scanning)")
		content += "\n" + warning
	}

	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorBorder).
		Width(width - 2)

	return style.Render(content)
}

func renderProgressBar(progress float64, width int) string {
	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}
	filled := int(progress * float64(width))
	empty := width - filled

	bar := OnlineStyle.Render(strings.Repeat("█", filled)) +
		SubtleStyle.Render(strings.Repeat("░", empty))
	return fmt.Sprintf("%s %d%%", bar, int(progress*100))
}
