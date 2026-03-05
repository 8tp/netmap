package scanner

import (
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/8tp/netmap/internal/models"
)

// ScanPorts scans the given ports on a host using TCP connect.
func ScanPorts(ip string, ports []int) []models.Port {
	var (
		mu      sync.Mutex
		results []models.Port
		wg      sync.WaitGroup
		sem     = make(chan struct{}, 10) // 10 concurrent per host
	)
	for _, port := range ports {
		wg.Add(1)
		sem <- struct{}{}
		go func(p int) {
			defer wg.Done()
			defer func() { <-sem }()
			addr := fmt.Sprintf("%s:%d", ip, p)
			conn, err := net.DialTimeout("tcp", addr, 1*time.Second)
			if err != nil {
				return
			}
			conn.Close()
			svc := models.PortServices[p]
			if svc == "" {
				svc = fmt.Sprintf("port-%d", p)
			}
			mu.Lock()
			results = append(results, models.Port{
				Number:  p,
				Service: svc,
				State:   models.PortOpen,
			})
			mu.Unlock()
		}(port)
	}
	wg.Wait()
	return results
}
