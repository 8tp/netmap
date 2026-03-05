package scanner

import (
	"fmt"
	"net"
	"time"
)

// MeasureLatency measures round-trip time to a host.
// It tries TCP connect to known open ports, falling back to port 80.
func MeasureLatency(ip string, openPorts []int) (time.Duration, error) {
	ports := []int{80, 443, 22}
	if len(openPorts) > 0 {
		ports = openPorts
	}
	for _, port := range ports {
		start := time.Now()
		conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", ip, port), 2*time.Second)
		if err == nil {
			conn.Close()
			return time.Since(start), nil
		}
	}
	return 0, fmt.Errorf("could not measure latency for %s", ip)
}
