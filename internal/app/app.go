package app

import (
	"net"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/8tp/netmap/internal/export"
	"github.com/8tp/netmap/internal/models"
	"github.com/8tp/netmap/internal/scanner"
	"github.com/8tp/netmap/internal/ui"
)

type Panel int

const (
	PanelTopology Panel = iota
	PanelDetail
	PanelTable
)

type Model struct {
	state       *models.ScanState
	config      scanner.ScanConfig
	width       int
	height      int
	activePanel Panel
	selectedIdx int
	sortedHosts []*models.Host
	sortField   ui.SortField
	showHelp    bool
	showTopo    bool
	paused      bool
	countdown   int
	refreshSec  int
	scrollOff   int
	topoScroll  int
	statusMsg   string
	statusTimer int
	program     *tea.Program
}

func NewModel(cfg scanner.ScanConfig, refreshSec int) Model {
	return Model{
		state:       models.NewScanState(),
		config:      cfg,
		activePanel: PanelTable,
		showTopo:    true,
		refreshSec:  refreshSec,
		countdown:   refreshSec,
		sortField:   ui.SortByIP,
	}
}

func (m *Model) SetProgram(p *tea.Program) {
	m.program = p
}

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(
		tickCmd(),
		func() tea.Msg {
			// Trigger initial scan
			return triggerScanMsg{}
		},
	)
}

type triggerScanMsg struct{}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case tickMsg:
		if !m.paused && !m.state.IsScanning {
			m.countdown--
			if m.countdown <= 0 {
				m.countdown = m.refreshSec
				return m, tea.Batch(tickCmd(), func() tea.Msg {
					return triggerScanMsg{}
				})
			}
		}
		if m.statusTimer > 0 {
			m.statusTimer--
			if m.statusTimer == 0 {
				m.statusMsg = ""
			}
		}
		m.updateHostList()
		return m, tickCmd()

	case triggerScanMsg:
		if m.state.IsScanning {
			return m, nil
		}
		go scanner.RunScan(m.program, m.state, m.config)
		return m, nil

	case scanner.ScanProgressMsg:
		m.state.Lock()
		m.state.Phase = msg.Phase
		m.state.Progress = msg.Progress
		m.state.Unlock()
		m.updateHostList()
		return m, nil

	case scanner.HostDiscoveredMsg:
		m.updateHostList()
		return m, nil

	case scanner.ScanCompleteMsg:
		m.countdown = m.refreshSec
		m.updateHostList()
		return m, nil
	}

	return m, nil
}

func (m *Model) handleKey(msg tea.KeyMsg) (*Model, tea.Cmd) {
	key := msg.String()

	// Help overlay intercepts
	if m.showHelp {
		if key == "?" || key == "esc" || key == "q" {
			m.showHelp = false
		}
		return m, nil
	}

	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		return m, tea.Quit
	case "?":
		m.showHelp = true
	case "tab":
		m.activePanel = (m.activePanel + 1) % 3
	case "up", "k":
		if m.activePanel == PanelTopology {
			if m.topoScroll > 0 {
				m.topoScroll--
			}
		} else {
			if m.selectedIdx > 0 {
				m.selectedIdx--
			}
		}
	case "down", "j":
		if m.activePanel == PanelTopology {
			m.topoScroll++
		} else {
			if m.selectedIdx < len(m.sortedHosts)-1 {
				m.selectedIdx++
			}
		}
	case "enter":
		// Already shows detail for selected
	case "t":
		m.showTopo = !m.showTopo
	case "r":
		if !m.state.IsScanning {
			m.countdown = m.refreshSec
			go scanner.RunScan(m.program, m.state, m.config)
			m.setStatus("Rescanning...")
		}
	case "s":
		m.sortField = (m.sortField + 1) % 4
		m.updateHostList()
		m.setStatus("Sort: " + ui.SortFieldName(m.sortField))
	case "e":
		filename, err := export.ExportJSON(m.state)
		if err != nil {
			m.setStatus("Export error: " + err.Error())
		} else {
			m.setStatus("Exported: " + filename)
		}
	case "p":
		m.paused = !m.paused
		if m.paused {
			m.setStatus("Auto-refresh paused")
		} else {
			m.setStatus("Auto-refresh resumed")
		}
	}

	return m, nil
}

func (m *Model) setStatus(msg string) {
	m.statusMsg = msg
	m.statusTimer = 3
}

func (m *Model) updateHostList() {
	allHosts := m.state.GetHostList()

	// Filter out phantom entries (no MAC = never actually discovered)
	hosts := make([]*models.Host, 0, len(allHosts))
	for _, h := range allHosts {
		if h.MAC != "" {
			hosts = append(hosts, h)
		}
	}

	switch m.sortField {
	case ui.SortByIP:
		sort.Slice(hosts, func(i, j int) bool {
			return ipToInt(hosts[i].IP) < ipToInt(hosts[j].IP)
		})
	case ui.SortByLatency:
		sort.Slice(hosts, func(i, j int) bool {
			return hosts[i].LatencyMs < hosts[j].LatencyMs
		})
	case ui.SortByPorts:
		sort.Slice(hosts, func(i, j int) bool {
			return len(hosts[i].OpenPorts()) > len(hosts[j].OpenPorts())
		})
	case ui.SortByVendor:
		sort.Slice(hosts, func(i, j int) bool {
			return hosts[i].Vendor < hosts[j].Vendor
		})
	}

	m.sortedHosts = hosts
	if m.selectedIdx >= len(hosts) {
		m.selectedIdx = len(hosts) - 1
	}
	if m.selectedIdx < 0 {
		m.selectedIdx = 0
	}
}

func ipToInt(ipStr string) uint32 {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return 0
	}
	ip = ip.To4()
	if ip == nil {
		return 0
	}
	return uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3])
}

func (m *Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Initializing..."
	}

	var sections []string

	// Header
	header := ui.RenderHeader(m.state, m.width, m.countdown)
	sections = append(sections, header)

	headerHeight := strings.Count(header, "\n") + 1
	footerHeight := 2
	remainingHeight := m.height - headerHeight - footerHeight

	if m.showHelp {
		helpOverlay := ui.RenderHelp(m.width, m.height)
		centered := lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, helpOverlay)
		return centered
	}

	var selectedHost *models.Host
	if m.selectedIdx >= 0 && m.selectedIdx < len(m.sortedHosts) {
		selectedHost = m.sortedHosts[m.selectedIdx]
	}

	if m.showTopo {
		// Split: topology + detail on top, table on bottom
		topHeight := remainingHeight * 55 / 100
		bottomHeight := remainingHeight - topHeight

		topoWidth := m.width * 60 / 100
		detailWidth := m.width - topoWidth

		var topo string
		topo, m.topoScroll = ui.RenderTopology(m.sortedHosts, selectedIP(selectedHost),
			topoWidth, topHeight, m.activePanel == PanelTopology, m.topoScroll)
		detail := ui.RenderDetail(selectedHost, detailWidth, topHeight,
			m.activePanel == PanelDetail)

		topRow := lipgloss.JoinHorizontal(lipgloss.Top, topo, detail)
		sections = append(sections, topRow)

		table := ui.RenderTable(m.sortedHosts, m.selectedIdx, m.width, bottomHeight,
			m.activePanel == PanelTable, m.scrollOff)
		sections = append(sections, table)
	} else {
		// Full table + detail
		tableWidth := m.width * 65 / 100
		detailWidth := m.width - tableWidth

		table := ui.RenderTable(m.sortedHosts, m.selectedIdx, tableWidth, remainingHeight,
			m.activePanel == PanelTable, m.scrollOff)
		detail := ui.RenderDetail(selectedHost, detailWidth, remainingHeight,
			m.activePanel == PanelDetail)

		row := lipgloss.JoinHorizontal(lipgloss.Top, table, detail)
		sections = append(sections, row)
	}

	// Footer
	var footerParts []string
	footerParts = append(footerParts, "↑↓ Select")
	footerParts = append(footerParts, "Enter Detail")
	footerParts = append(footerParts, "t Topology")
	footerParts = append(footerParts, "r Rescan")
	footerParts = append(footerParts, "s Sort")
	footerParts = append(footerParts, "e Export")
	if m.paused {
		footerParts = append(footerParts, "p Resume")
	} else {
		footerParts = append(footerParts, "p Pause")
	}
	footerParts = append(footerParts, "? Help")
	footerParts = append(footerParts, "q Quit")

	footer := ui.HelpStyle.Render("  " + strings.Join(footerParts, "  "))
	if m.statusMsg != "" {
		footer = ui.OnlineStyle.Render("  "+m.statusMsg) + "  " + footer
	}
	sections = append(sections, footer)

	return strings.Join(sections, "\n")
}

func selectedIP(h *models.Host) string {
	if h == nil {
		return ""
	}
	return h.IP
}
