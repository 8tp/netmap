package models

import (
	"sync"
	"time"
)

type PortState string

const (
	PortOpen   PortState = "open"
	PortClosed PortState = "closed"
)

type Port struct {
	Number  int       `json:"port"`
	Service string    `json:"service"`
	State   PortState `json:"state"`
}

type HostStatus string

const (
	StatusOnline  HostStatus = "online"
	StatusOffline HostStatus = "offline"
)

type Host struct {
	IP         string     `json:"ip"`
	MAC        string     `json:"mac"`
	Vendor     string     `json:"vendor"`
	Hostname   string     `json:"hostname"`
	DeviceType string     `json:"device_type"`
	LatencyMs  float64    `json:"latency_ms"`
	Status     HostStatus `json:"status"`
	Ports      []Port     `json:"ports"`
	FirstSeen  time.Time  `json:"first_seen"`
	LastSeen   time.Time  `json:"last_seen"`

	// Internal tracking
	LatencyHistory []float64 `json:"-"`
	MissedScans    int       `json:"-"`
	IsGateway      bool      `json:"-"`
	IsLocal        bool      `json:"-"`
}

func (h *Host) OpenPorts() []Port {
	var open []Port
	for _, p := range h.Ports {
		if p.State == PortOpen {
			open = append(open, p)
		}
	}
	return open
}

type ScanResult struct {
	ScanTime  time.Time `json:"scan_time"`
	Interface string    `json:"interface"`
	Subnet    string    `json:"subnet"`
	LocalIP   string    `json:"local_ip"`
	Gateway   string    `json:"gateway"`
	Hosts     []*Host   `json:"hosts"`
}

type ScanState struct {
	mu             sync.RWMutex
	Hosts          map[string]*Host
	Phase          string
	Progress       float64
	IsScanning     bool
	Interface      string
	Subnet         string
	LocalIP        string
	Gateway        string
	TotalHosts     int
	IsRoot         bool
}

func NewScanState() *ScanState {
	return &ScanState{
		Hosts: make(map[string]*Host),
	}
}

func (s *ScanState) Lock()    { s.mu.Lock() }
func (s *ScanState) Unlock()  { s.mu.Unlock() }
func (s *ScanState) RLock()   { s.mu.RLock() }
func (s *ScanState) RUnlock() { s.mu.RUnlock() }

func (s *ScanState) GetHostList() []*Host {
	s.mu.RLock()
	defer s.mu.RUnlock()
	hosts := make([]*Host, 0, len(s.Hosts))
	for _, h := range s.Hosts {
		hosts = append(hosts, h)
	}
	return hosts
}

func (s *ScanState) UpdateHost(ip string, fn func(*Host)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.Hosts[ip]
	if !ok {
		h = &Host{
			IP:        ip,
			Status:    StatusOnline,
			FirstSeen: time.Now(),
		}
		s.Hosts[ip] = h
	}
	fn(h)
	h.LastSeen = time.Now()
}

// Common port to service name mapping
var PortServices = map[int]string{
	21:    "FTP",
	22:    "SSH",
	23:    "Telnet",
	25:    "SMTP",
	53:    "DNS",
	80:    "HTTP",
	110:   "POP3",
	135:   "MSRPC",
	139:   "NetBIOS",
	143:   "IMAP",
	443:   "HTTPS",
	445:   "SMB",
	993:   "IMAPS",
	995:   "POP3S",
	1433:  "MSSQL",
	1521:  "Oracle",
	3306:  "MySQL",
	3389:  "RDP",
	5000:  "UPnP",
	5001:  "Synology",
	5432:  "PostgreSQL",
	5900:  "VNC",
	6379:  "Redis",
	8080:  "HTTP-Alt",
	8443:  "HTTPS-Alt",
	8888:  "HTTP-Alt2",
	9090:  "Prometheus",
	9100:  "Print",
	27017: "MongoDB",
	631:   "IPP",
}

// Top N common ports
var TopPorts = []int{
	21, 22, 23, 25, 53, 80, 110, 135, 139, 143,
	443, 445, 993, 995, 1433, 1521, 3306, 3389,
	5000, 5001, 5432, 5900, 6379, 8080, 8443,
	8888, 9090, 9100, 27017, 631,
}
