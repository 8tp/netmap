package network

import (
	"net"
	"strings"
	"time"
)

func ReverseDNS(ip string) string {
	done := make(chan string, 1)
	go func() {
		names, err := net.LookupAddr(ip)
		if err != nil || len(names) == 0 {
			done <- ""
			return
		}
		name := strings.TrimSuffix(names[0], ".")
		done <- name
	}()
	select {
	case name := <-done:
		return name
	case <-time.After(2 * time.Second):
		return ""
	}
}
