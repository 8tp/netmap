package scanner

import (
	"net"
	"os"
	"sort"

	"github.com/8tp/netmap/internal/models"
	netinfo "github.com/8tp/netmap/internal/network"

	tea "github.com/charmbracelet/bubbletea"
)

type ScanConfig struct {
	Interface string
	Range     string
	Ports     []int
	TopPorts  int
	FastMode  bool
}

// Messages sent to the Bubble Tea program during scanning
type ScanProgressMsg struct {
	Phase    string
	Progress float64
}

type HostDiscoveredMsg struct {
	IP  string
	MAC string
}

type ScanCompleteMsg struct{}

// RunScan performs the full scan pipeline, sending messages to the Bubble Tea program.
func RunScan(p *tea.Program, state *models.ScanState, cfg ScanConfig) {
	state.Lock()
	state.IsScanning = true
	state.Phase = "Discovering hosts..."
	state.Progress = 0
	state.IsRoot = os.Geteuid() == 0
	state.Unlock()

	iface, err := netinfo.DetectInterface(cfg.Interface)
	if err != nil {
		state.Lock()
		state.IsScanning = false
		state.Phase = "Error: " + err.Error()
		state.Unlock()
		p.Send(ScanCompleteMsg{})
		return
	}

	// Override range if specified
	if cfg.Range != "" {
		_, ipNet, err := net.ParseCIDR(cfg.Range)
		if err == nil {
			iface.Network = ipNet
		}
	}

	state.Lock()
	state.Interface = iface.Name
	state.Subnet = iface.Network.String()
	state.LocalIP = iface.IP.String()
	state.Gateway = iface.Gateway
	ones, bits := iface.Network.Mask.Size()
	state.TotalHosts = (1 << (bits - ones)) - 2
	state.Unlock()

	// Mark existing hosts as potentially offline
	state.Lock()
	for _, h := range state.Hosts {
		h.MissedScans++
		if h.MissedScans >= 2 {
			h.Status = models.StatusOffline
		}
	}
	state.Unlock()

	p.Send(ScanProgressMsg{Phase: "Discovering hosts...", Progress: 0.1})

	// Phase 1: Host discovery — collect raw results first
	type rawHost struct {
		ip  string
		mac string
	}
	var discovered []rawHost

	onHost := func(ip string, mac net.HardwareAddr) {
		discovered = append(discovered, rawHost{ip: ip, mac: mac.String()})
	}

	if os.Geteuid() == 0 {
		_ = ARPScan(iface, onHost)
	} else {
		_ = FallbackScan(iface, onHost)
	}

	// ARP proxy detection: if a single MAC owns too many IPs, it's a proxy
	// (captive portal / NAT gateway responding for all IPs).
	// Threshold: if one MAC has > 10 IPs, collapse to just the gateway IP.
	macCount := make(map[string]int)
	for _, d := range discovered {
		macCount[d.mac]++
	}
	proxyMACs := make(map[string]bool)
	for mac, count := range macCount {
		if count > 10 {
			proxyMACs[mac] = true
		}
	}

	for _, d := range discovered {
		// If this MAC is a proxy, only keep the gateway IP entry
		if proxyMACs[d.mac] {
			if d.ip != iface.Gateway && d.ip != iface.IP.String() {
				continue
			}
		}
		state.UpdateHost(d.ip, func(h *models.Host) {
			h.MAC = d.mac
			h.Status = models.StatusOnline
			h.MissedScans = 0
			h.Vendor = netinfo.LookupVendor(d.mac)
			if d.ip == iface.Gateway {
				h.IsGateway = true
			}
			if d.ip == iface.IP.String() {
				h.IsLocal = true
			}
		})
		p.Send(HostDiscoveredMsg{IP: d.ip, MAC: d.mac})
	}

	// Remove previously-stored hosts that are now recognized as proxy ghosts
	state.Lock()
	for ip, h := range state.Hosts {
		if proxyMACs[h.MAC] && ip != iface.Gateway && ip != iface.IP.String() {
			delete(state.Hosts, ip)
		}
	}
	state.Unlock()

	if len(proxyMACs) > 0 {
		state.Lock()
		state.Phase = "ARP proxy detected, filtered duplicates"
		state.Unlock()
	}

	p.Send(ScanProgressMsg{Phase: "Identifying hosts...", Progress: 0.4})

	// Phase 2: Host identification (DNS, device type)
	hosts := state.GetHostList()
	for i, h := range hosts {
		if h.Status == models.StatusOffline {
			continue
		}
		hostname := netinfo.ReverseDNS(h.IP)
		state.UpdateHost(h.IP, func(host *models.Host) {
			if hostname != "" {
				host.Hostname = hostname
			}
		})
		progress := 0.4 + 0.2*float64(i+1)/float64(len(hosts))
		p.Send(ScanProgressMsg{Phase: "Identifying hosts...", Progress: progress})
	}

	// Phase 3: Port scanning
	if !cfg.FastMode {
		ports := cfg.Ports
		if len(ports) == 0 {
			n := cfg.TopPorts
			if n <= 0 {
				n = 50
			}
			if n > len(models.TopPorts) {
				n = len(models.TopPorts)
			}
			ports = models.TopPorts[:n]
		}

		p.Send(ScanProgressMsg{Phase: "Scanning ports...", Progress: 0.6})

		onlineHosts := make([]*models.Host, 0)
		for _, h := range hosts {
			if h.Status == models.StatusOnline && !h.IsLocal {
				onlineHosts = append(onlineHosts, h)
			}
		}

		for i, h := range onlineHosts {
			openPorts := ScanPorts(h.IP, ports)
			state.UpdateHost(h.IP, func(host *models.Host) {
				host.Ports = openPorts
				var portNums []int
				for _, p := range openPorts {
					portNums = append(portNums, p.Number)
				}
				host.DeviceType = netinfo.DeviceTypeHeuristic(host.Vendor, portNums)
			})
			progress := 0.6 + 0.3*float64(i+1)/float64(len(onlineHosts))
			p.Send(ScanProgressMsg{Phase: "Scanning ports...", Progress: progress})
		}
	}

	// Phase 4: Latency measurement
	p.Send(ScanProgressMsg{Phase: "Measuring latency...", Progress: 0.9})

	hosts = state.GetHostList() // Refresh after proxy filtering
	for _, h := range hosts {
		if h.Status == models.StatusOffline || h.IsLocal {
			continue
		}
		var portNums []int
		for _, p := range h.OpenPorts() {
			portNums = append(portNums, p.Number)
		}
		latency, err := MeasureLatency(h.IP, portNums)
		if err == nil {
			state.UpdateHost(h.IP, func(host *models.Host) {
				host.LatencyMs = float64(latency.Microseconds()) / 1000.0
				host.LatencyHistory = append(host.LatencyHistory, host.LatencyMs)
				if len(host.LatencyHistory) > 20 {
					host.LatencyHistory = host.LatencyHistory[len(host.LatencyHistory)-20:]
				}
			})
		}
	}

	// Sort ports by number
	state.Lock()
	for _, h := range state.Hosts {
		sort.Slice(h.Ports, func(i, j int) bool {
			return h.Ports[i].Number < h.Ports[j].Number
		})
	}
	state.IsScanning = false
	state.Phase = "Scan complete"
	state.Progress = 1.0
	state.Unlock()

	// Mark gateway and local IP on existing entries only
	state.Lock()
	if iface.Gateway != "" {
		if h, ok := state.Hosts[iface.Gateway]; ok {
			h.IsGateway = true
			if h.DeviceType == "" || h.DeviceType == "Device" {
				h.DeviceType = "Router"
			}
		}
	}
	if h, ok := state.Hosts[iface.IP.String()]; ok {
		h.IsLocal = true
		h.Status = models.StatusOnline
		h.MissedScans = 0
	}
	state.Unlock()

	p.Send(ScanCompleteMsg{})
}
