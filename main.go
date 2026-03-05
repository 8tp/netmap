// netmap - Visual network topology mapper and scanner TUI
//
// Requires libpcap for ARP scanning:
//   macOS: available via Xcode command line tools or `brew install libpcap`
//   Linux: `apt install libpcap-dev` or equivalent
//
// ARP scanning requires root/sudo. Without root, netmap falls back to
// parsing the ARP cache and TCP-based discovery.
package main

import "github.com/8tp/netmap/cmd"

func main() {
	cmd.Execute()
}
