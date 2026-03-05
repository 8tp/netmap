package scanner

import (
	"net"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	netinfo "github.com/8tp/netmap/internal/network"
)

// FallbackScan discovers hosts without root by parsing arp -a and doing a ping sweep.
func FallbackScan(iface *netinfo.InterfaceInfo, onHost func(ip string, mac net.HardwareAddr)) error {
	// First, do a quick ping sweep to populate the ARP cache.
	// Limit to /24 or smaller to avoid blasting huge subnets.
	hosts := netinfo.SubnetHosts(iface.Network)
	if len(hosts) > 254 {
		hosts = hosts[:254]
	}

	sem := make(chan struct{}, 100)
	var wg sync.WaitGroup
	for _, ip := range hosts {
		wg.Add(1)
		sem <- struct{}{}
		go func(ip net.IP) {
			defer wg.Done()
			defer func() { <-sem }()
			conn, err := net.DialTimeout("tcp", ip.String()+":80", 200*time.Millisecond)
			if err == nil {
				conn.Close()
			}
		}(ip)
	}
	wg.Wait()

	// Now parse arp -a
	out, err := exec.Command("arp", "-a").Output()
	if err != nil {
		return err
	}

	// macOS format: hostname (ip) at mac on iface [ifscope] ...
	// We filter to entries on the target interface.
	re := regexp.MustCompile(`\((\d+\.\d+\.\d+\.\d+)\)\s+at\s+([0-9a-fA-F:]+)\s+on\s+(\S+)`)
	for _, line := range strings.Split(string(out), "\n") {
		matches := re.FindStringSubmatch(line)
		if len(matches) < 4 {
			continue
		}
		ip := matches[1]
		macStr := matches[2]
		onIface := matches[3]

		// Only include entries for our target interface
		if onIface != iface.Name {
			continue
		}
		// Skip incomplete/broadcast
		if macStr == "(incomplete)" || macStr == "ff:ff:ff:ff:ff:ff" || macStr == "0:0:0:0:0:0" {
			continue
		}
		mac, err := net.ParseMAC(macStr)
		if err != nil {
			continue
		}
		if !iface.Network.Contains(net.ParseIP(ip)) {
			continue
		}
		onHost(ip, mac)
	}
	return nil
}
