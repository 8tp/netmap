package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func RenderHelp(width, height int) string {
	lines := []string{
		"",
		TitleStyle.Render("  netmap - Network Topology Mapper"),
		"",
		"  Navigation:",
		"    ↑/k      Move up",
		"    ↓/j      Move down",
		"    Tab      Cycle panel focus",
		"    Enter    Select host",
		"",
		"  Actions:",
		"    t        Toggle topology/table view",
		"    r        Rescan network",
		"    s        Cycle sort order",
		"    e        Export to JSON",
		"    p        Pause/resume auto-refresh",
		"",
		"  General:",
		"    ?        Toggle this help",
		"    q/Esc    Quit (or close overlay)",
		"",
	}

	content := strings.Join(lines, "\n")

	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorActiveBord).
		Width(width/2).
		Height(height/2).
		Align(lipgloss.Left).
		SetString("Help")

	return style.Render(content)
}
