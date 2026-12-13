package cmd

import (
	"testing"

	"github.com/zemation/sysinfo/system"
)

func TestFilterNetworkInterfaces(t *testing.T) {
	ifaces := []system.NetworkInterface{
		{Name: "Ethernet", IP: "192.168.0.16", RX: "3.0 MB", TX: "30.8 GB"},
		{Name: "Wi-Fi", IP: "169.254.88.197", RX: "0 B", TX: "0 B"},
		{Name: "Loopback", IP: "127.0.0.1", RX: "0 B", TX: "0 B"},
	}

	shown, hidden := filterNetworkInterfaces(ifaces, false)
	if len(shown) != 1 || shown[0].Name != "Ethernet" || hidden != 2 {
		t.Fatalf("got shown=%v hidden=%d, want 1 active (Ethernet) and 2 hidden", shown, hidden)
	}

	allShown, allHidden := filterNetworkInterfaces(ifaces, true)
	if len(allShown) != 3 || allHidden != 0 {
		t.Fatalf("with showAll=true got len=%d hidden=%d, want 3 and 0", len(allShown), allHidden)
	}

	// Fallback when every interface is inactive
	onlyInactive := []system.NetworkInterface{
		{Name: "Loopback", IP: "127.0.0.1", RX: "0 B", TX: "0 B"},
	}
	fallback, fHidden := filterNetworkInterfaces(onlyInactive, false)
	if len(fallback) != 1 || fHidden != 0 {
		t.Fatalf("expected fallback to show all when all inactive, got len=%d hidden=%d", len(fallback), fHidden)
	}
}

func TestSortAndFilterPorts(t *testing.T) {
	ports := []system.PortInfo{
		{Port: "8080", Proto: "TCP", State: "LISTEN", PID: "100", Command: "node.exe"},
		{Port: "80", Proto: "TCP", State: "LISTEN", PID: "4", Command: "System"},
		{Port: "53", Proto: "UDP", State: "LISTEN", PID: "200", Command: "dns"},
		{Port: "443", Proto: "TCP", State: "LISTEN", PID: "100", Command: "node.exe"},
	}

	sorted := sortAndFilterPorts(ports, "", "")
	wantOrder := []string{"53", "80", "443", "8080"}
	for i, w := range wantOrder {
		if sorted[i].Port != w {
			t.Fatalf("sorted[%d].Port = %q, want %q", i, sorted[i].Port, w)
		}
	}

	tcpNode := sortAndFilterPorts(ports, "tcp", "node")
	if len(tcpNode) != 2 || tcpNode[0].Port != "443" || tcpNode[1].Port != "8080" {
		t.Fatalf("unexpected filtered ports: %+v", tcpNode)
	}
}
