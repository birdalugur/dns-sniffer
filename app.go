package main

import (
	"fmt"
	"log"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
)

func main() {
	iface := "eno1"

	handle, err := pcap.OpenLive(iface, 1600, true, pcap.BlockForever)
	if err != nil {
		log.Fatal(err)
	}
	defer handle.Close()

	handle.SetBPFFilter("udp port 53")

	fmt.Println("Listening for DNS traffic...")

	packetSource := gopacket.NewPacketSource(handle, handle.LinkType())
	for packet := range packetSource.Packets() {

		ipLayer := packet.Layer(layers.LayerTypeIPv4)
		dnsLayer := packet.Layer(layers.LayerTypeDNS)

		if ipLayer == nil || dnsLayer == nil {
			continue
		}

		ip := ipLayer.(*layers.IPv4)
		dns := dnsLayer.(*layers.DNS)

		for _, q := range dns.Questions {
			fmt.Printf(
				"[DNS] %s → %s\n",
				ip.SrcIP,
				string(q.Name),
			)
		}
	}
}
