package network

import (
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"strings"
)

type InterfaceInfo struct {
	Name    string
	IP      net.IP
	Network *net.IPNet
	Gateway string
}

func DetectInterface(name string) (*InterfaceInfo, error) {
	if name != "" {
		return getInterfaceInfo(name)
	}
	// Auto-detect: find the first non-loopback interface with an IPv4 address
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("listing interfaces: %w", err)
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
			continue
		}
		info, err := getInterfaceInfo(iface.Name)
		if err == nil && info.IP != nil {
			return info, nil
		}
	}
	return nil, fmt.Errorf("no suitable network interface found")
}

func getInterfaceInfo(name string) (*InterfaceInfo, error) {
	iface, err := net.InterfaceByName(name)
	if err != nil {
		return nil, fmt.Errorf("interface %s: %w", name, err)
	}
	addrs, err := iface.Addrs()
	if err != nil {
		return nil, fmt.Errorf("addresses for %s: %w", name, err)
	}
	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok {
			continue
		}
		ip4 := ipNet.IP.To4()
		if ip4 == nil {
			continue
		}
		gw := detectGateway(name)
		return &InterfaceInfo{
			Name:    name,
			IP:      ip4,
			Network: ipNet,
			Gateway: gw,
		}, nil
	}
	return nil, fmt.Errorf("no IPv4 address on interface %s", name)
}

func detectGateway(ifaceName string) string {
	switch runtime.GOOS {
	case "darwin":
		out, err := exec.Command("route", "-n", "get", "default").Output()
		if err != nil {
			return ""
		}
		for _, line := range strings.Split(string(out), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "gateway:") {
				return strings.TrimSpace(strings.TrimPrefix(line, "gateway:"))
			}
		}
	case "linux":
		out, err := exec.Command("ip", "route", "show", "default").Output()
		if err != nil {
			return ""
		}
		fields := strings.Fields(string(out))
		for i, f := range fields {
			if f == "via" && i+1 < len(fields) {
				return fields[i+1]
			}
		}
	}
	return ""
}

func SubnetHosts(network *net.IPNet) []net.IP {
	var ips []net.IP
	ip := network.IP.Mask(network.Mask)
	for inc(ip); network.Contains(ip); inc(ip) {
		newIP := make(net.IP, len(ip))
		copy(newIP, ip)
		ips = append(ips, newIP)
	}
	// Remove broadcast (last)
	if len(ips) > 1 {
		ips = ips[:len(ips)-1]
	}
	return ips
}

func inc(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}
