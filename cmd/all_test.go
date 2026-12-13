package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/zemation/sysinfo/system"
	"github.com/zemation/sysinfo/ui"
)

func TestRenderDashboardLayout(t *testing.T) {
	ui.NoColor = true
	defer func() { ui.NoColor = false }()

	var buf bytes.Buffer
	renderDashboard(
		&buf,
		120,
		"Windows 10 Home (22H2)",
		"10.0.19045.6466",
		"31.9 GB",
		"26.9 GB",
		system.GPUInfo{
			Name:          "NVIDIA GeForce RTX 5070",
			DriverVersion: "621.01",
			MemoryTotal:   "12227 MiB",
			MemoryUsed:    "8800 MiB",
			Utilization:   "44 %",
		},
		[]system.DiskInfo{
			{Mount: `C:\`, Total: "930.9 GB", Used: "874.0 GB", Free: "56.9 GB", Percent: "94%"},
		},
		nil,
		[]system.NetworkInterface{
			{Name: "Ethernet", IP: "192.168.0.16", RX: "20.9 MB", TX: "70.6 GB"},
		},
		7,
		nil,
		[]system.Process{
			{PID: "25388", CPU: "0.4%", Command: "Discord.exe"},
		},
		nil,
		[]system.Process{
			{PID: "25388", Memory: "9.7%", Command: "Discord.exe"},
		},
		nil,
	)

	out := buf.String()
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) < 10 {
		t.Fatalf("expected multi-row dashboard, got %d lines", len(lines))
	}
	for i, line := range lines {
		if w := ui.VisibleLen(line); w != 120 {
			t.Fatalf("dashboard line %d width = %d, want 120 (%q)", i, w, line)
		}
	}
	if !strings.Contains(out, "╭─ System") || !strings.Contains(out, "╭─ GPU") {
		t.Fatalf("expected System and GPU side-by-side cards in output:\n%s", out)
	}
}
