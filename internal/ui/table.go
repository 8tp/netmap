package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/8tp/netmap/internal/models"
)

type SortField int

const (
	SortByIP SortField = iota
	SortByLatency
	SortByPorts
	SortByVendor
)

func SortFieldName(s SortField) string {
	switch s {
	case SortByIP:
		return "IP"
	case SortByLatency:
		return "Latency"
	case SortByPorts:
		return "Ports"
	case SortByVendor:
		return "Vendor"
	}
	return "IP"
}

func RenderTable(hosts []*models.Host, selectedIdx int, width, height int, active bool, scrollOffset int) string {
	// Header row
	header := fmt.Sprintf(" %-17s %-19s %-14s %-8s %-7s",
		"IP", "MAC", "Vendor", "Latency", "Ports")
	headerLine := lipgloss.NewStyle().Bold(true).Foreground(ColorTitle).Render(header)

	var rows []string
	rows = append(rows, headerLine)

	maxRows := height - 4
	if maxRows < 1 {
		maxRows = 1
	}

	// Adjust scroll offset
	if selectedIdx >= scrollOffset+maxRows {
		scrollOffset = selectedIdx - maxRows + 1
	}
	if selectedIdx < scrollOffset {
		scrollOffset = selectedIdx
	}

	for i := scrollOffset; i < len(hosts) && i < scrollOffset+maxRows; i++ {
		h := hosts[i]
		marker := " "
		if h.IsLocal {
			marker = "◉"
		}

		ip := h.IP
		mac := h.MAC
		if len(mac) > 17 {
			mac = mac[:17]
		}
		vendor := h.Vendor
		if len(vendor) > 12 {
			vendor = vendor[:12]
		}
		var latency string
		if h.LatencyMs > 0 {
			latency = fmt.Sprintf("%.1fms", h.LatencyMs)
		} else {
			latency = "—"
		}
		openCount := len(h.OpenPorts())
		var ports string
		if openCount > 0 {
			ports = fmt.Sprintf("%d open", openCount)
		} else {
			ports = "—"
		}

		row := fmt.Sprintf(" %-17s %s%-18s %-14s %-8s %-7s",
			ip, marker, mac, vendor, latency, ports)

		if i == selectedIdx {
			row = SelectedStyle.Render(row)
		} else if h.IsLocal {
			row = LocalStyle.Render(row)
		} else if h.Status == models.StatusOffline {
			row = OfflineStyle.Render(row)
		} else if h.LatencyMs > 50 {
			row = HighLatStyle.Render(row)
		}

		rows = append(rows, row)
	}

	content := strings.Join(rows, "\n")

	return panelWithTitle("All Hosts", content, width, height, active)
}
