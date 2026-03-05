package export

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/8tp/netmap/internal/models"
)

func ExportJSON(state *models.ScanState) (string, error) {
	state.RLock()
	defer state.RUnlock()

	result := models.ScanResult{
		ScanTime:  time.Now(),
		Interface: state.Interface,
		Subnet:    state.Subnet,
		LocalIP:   state.LocalIP,
		Gateway:   state.Gateway,
	}

	for _, h := range state.Hosts {
		result.Hosts = append(result.Hosts, h)
	}

	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal: %w", err)
	}

	filename := fmt.Sprintf("netmap_%s.json", time.Now().Format("20060102_150405"))
	if err := os.WriteFile(filename, data, 0644); err != nil {
		return "", fmt.Errorf("write %s: %w", filename, err)
	}
	return filename, nil
}
