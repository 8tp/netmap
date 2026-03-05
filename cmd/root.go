package cmd

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/8tp/netmap/internal/app"
	"github.com/8tp/netmap/internal/scanner"
)

var (
	ifaceName  string
	cidrRange  string
	portsFlag  string
	topPorts   int
	fastMode   bool
	refreshSec int
	exportFile string
)

var rootCmd = &cobra.Command{
	Use:   "netmap",
	Short: "Visual network topology mapper and scanner TUI",
	Long: `netmap discovers devices on your local network, probes for open ports,
measures latency, and renders an interactive network topology graph
directly in the terminal.

ARP scanning requires root/sudo. Without root, netmap falls back to
parsing the ARP cache and TCP-based discovery.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := scanner.ScanConfig{
			Interface: ifaceName,
			Range:     cidrRange,
			FastMode:  fastMode,
			TopPorts:  topPorts,
		}

		if portsFlag != "" {
			for _, p := range strings.Split(portsFlag, ",") {
				p = strings.TrimSpace(p)
				port, err := strconv.Atoi(p)
				if err != nil {
					return fmt.Errorf("invalid port %q: %w", p, err)
				}
				cfg.Ports = append(cfg.Ports, port)
			}
		}

		if refreshSec <= 0 {
			refreshSec = 30
		}

		model := app.NewModel(cfg, refreshSec)

		p := tea.NewProgram(&model, tea.WithAltScreen())
		model.SetProgram(p)

		if _, err := p.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringVarP(&ifaceName, "interface", "i", "", "Network interface to scan (default: auto-detect)")
	rootCmd.Flags().StringVarP(&cidrRange, "range", "r", "", "CIDR range to scan (default: derived from interface)")
	rootCmd.Flags().StringVar(&portsFlag, "ports", "", "Comma-separated list of ports to scan")
	rootCmd.Flags().IntVar(&topPorts, "top-ports", 0, "Scan the N most common ports (default: 50)")
	rootCmd.Flags().BoolVar(&fastMode, "fast", false, "Host discovery only, skip port scanning")
	rootCmd.Flags().IntVarP(&refreshSec, "refresh", "R", 30, "Auto-refresh interval in seconds")
	rootCmd.Flags().StringVar(&exportFile, "export", "", "Export results to JSON file on exit")
}
