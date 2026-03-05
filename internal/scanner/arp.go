// ARP scanning requires libpcap.
// macOS: available via Xcode command line tools or `brew install libpcap`
// Linux: `apt install libpcap-dev` or equivalent
package scanner

import (
	"fmt"
	"net"
	"time"

	netinfo "github.com/8tp/netmap/internal/network"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
)

func ARPScan(iface *netinfo.InterfaceInfo, onHost func(ip string, mac net.HardwareAddr)) error {
	netIface, err := net.InterfaceByName(iface.Name)
	if err != nil {
		return fmt.Errorf("interface %s: %w", iface.Name, err)
	}

	handle, err := pcap.OpenLive(iface.Name, 65536, true, pcap.BlockForever)
	if err != nil {
		return fmt.Errorf("pcap open: %w", err)
	}
	defer handle.Close()

	if err := handle.SetBPFFilter("arp"); err != nil {
		return fmt.Errorf("BPF filter: %w", err)
	}

	// Start listener in background
	stop := make(chan struct{})
	go func() {
		src := gopacket.NewPacketSource(handle, handle.LinkType())
		for {
			select {
			case <-stop:
				return
			default:
			}
			packet, err := src.NextPacket()
			if err != nil {
				continue
			}
			arpLayer := packet.Layer(layers.LayerTypeARP)
			if arpLayer == nil {
				continue
			}
			arp := arpLayer.(*layers.ARP)
			if arp.Operation != layers.ARPReply {
				continue
			}
			ip := net.IP(arp.SourceProtAddress).String()
			mac := net.HardwareAddr(arp.SourceHwAddress)
			onHost(ip, mac)
		}
	}()

	// Send ARP requests to all hosts in subnet
	hosts := netinfo.SubnetHosts(iface.Network)
	for _, targetIP := range hosts {
		if err := sendARP(handle, netIface, iface.IP, targetIP); err != nil {
			continue // Skip failed sends
		}
	}

	// Wait for replies
	time.Sleep(3 * time.Second)
	close(stop)
	return nil
}

func sendARP(handle *pcap.Handle, iface *net.Interface, srcIP, dstIP net.IP) error {
	eth := layers.Ethernet{
		SrcMAC:       iface.HardwareAddr,
		DstMAC:       net.HardwareAddr{0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
		EthernetType: layers.EthernetTypeARP,
	}
	arp := layers.ARP{
		AddrType:          layers.LinkTypeEthernet,
		Protocol:          layers.EthernetTypeIPv4,
		HwAddressSize:     6,
		ProtAddressSize:   4,
		Operation:         layers.ARPRequest,
		SourceHwAddress:   []byte(iface.HardwareAddr),
		SourceProtAddress: []byte(srcIP.To4()),
		DstHwAddress:      []byte{0, 0, 0, 0, 0, 0},
		DstProtAddress:    []byte(dstIP.To4()),
	}

	buf := gopacket.NewSerializeBuffer()
	opts := gopacket.SerializeOptions{
		FixLengths:       true,
		ComputeChecksums: true,
	}
	if err := gopacket.SerializeLayers(buf, opts, &eth, &arp); err != nil {
		return err
	}
	return handle.WritePacketData(buf.Bytes())
}
