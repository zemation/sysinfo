package cmd

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/spf13/cobra"
	"github.com/zemation/sysinfo/system"
	"github.com/zemation/sysinfo/ui"
)

type AllInfo struct {
	System            SystemInfo                `json:"system"`
	GPUDetails        system.GPUInfo            `json:"gpu_details"`
	DiskMounts        []system.DiskInfo         `json:"disk_mounts"`
	NetworkInterfaces []system.NetworkInterface `json:"network_interfaces"`
	TopCPUProcesses   []system.Process          `json:"top_cpu_processes"`
	TopMemProcesses   []system.Process          `json:"top_memory_processes"`
}

var allShowAllIfaces bool

var allCmd = &cobra.Command{
	Use:   "all",
	Short: "Show all system information",
	Run: func(cmd *cobra.Command, args []string) {
		out := cmd.OutOrStdout()
		distro, kernel := system.GetOSInfo()
		memTotal, memUsed := system.GetMemory()
		gpu := system.GetGPUInfo()
		disks, disksErr := system.GetDiskMounts()
		ifaces, ifacesErr := system.GetNetworkInterfaces()
		cpuProcs, cpuErr := system.GetTopProcessesByCPU(5)
		memProcs, memErr := system.GetTopProcessesByMemory(5)

		shownIfaces, hiddenIfaces := filterNetworkInterfaces(ifaces, allShowAllIfaces)

		if jsonOutput {
			info := AllInfo{
				System: SystemInfo{
					Host:     system.GetHostname(),
					IP:       system.GetIPAddress(),
					OS:       distro,
					Kernel:   kernel,
					Arch:     system.GetArch(),
					CPU:      system.GetCPU(),
					MemTotal: memTotal,
					MemUsed:  memUsed,
					Disk:     system.GetDisk(),
					Uptime:   system.GetUptime(),
					Load:     system.GetLoadAverage(),
					GPU:      gpu.Name,
				},
				GPUDetails:        gpu,
				DiskMounts:        disks,
				NetworkInterfaces: shownIfaces,
				TopCPUProcesses:   cpuProcs,
				TopMemProcesses:   memProcs,
			}
			b, _ := json.MarshalIndent(info, "", "  ")
			fmt.Fprintln(out, string(b))
			return
		}

		width := ui.TerminalWidth()
		if ui.IsTerminal() && width >= 104 {
			renderDashboard(out, width, distro, kernel, memTotal, memUsed, gpu, disks, disksErr, shownIfaces, hiddenIfaces, ifacesErr, cpuProcs, cpuErr, memProcs, memErr)
			return
		}

		renderStacked(out, width, distro, kernel, memTotal, memUsed, gpu, disks, disksErr, shownIfaces, hiddenIfaces, ifacesErr, cpuProcs, cpuErr, memProcs, memErr)
	},
}

func renderDashboard(
	out io.Writer,
	termWidth int,
	distro, kernel, memTotal, memUsed string,
	gpu system.GPUInfo,
	disks []system.DiskInfo, disksErr error,
	ifaces []system.NetworkInterface, hiddenIfaces int, ifacesErr error,
	cpuProcs []system.Process, cpuErr error,
	memProcs []system.Process, memErr error,
) {
	dashWidth := termWidth
	if dashWidth > 136 {
		dashWidth = 136
	}
	const gap = 2
	leftW := (dashWidth - gap) / 2
	rightW := dashWidth - gap - leftW
	leftInner := leftW - 4
	rightInner := rightW - 4

	barW := 10
	if leftInner < 46 {
		barW = 8
	}

	// Row 1: System | GPU
	sysLines := ui.RenderKV(buildSystemKV(distro, kernel, memTotal, memUsed, gpu, barW), leftInner)
	gpuLines := ui.RenderKV(buildGPUKV(gpu, barW), rightInner)
	sysLines, gpuLines = ui.EqualizeHeight(sysLines, gpuLines)
	row1 := ui.SideBySide(
		ui.Box("System", sysLines, leftW),
		ui.Box("GPU", gpuLines, rightW),
		leftW,
		gap,
	)
	ui.WriteLines(out, row1)

	// Row 2: Disk Mounts | Network Interfaces
	var diskLines []string
	if disksErr == nil {
		diskLines = buildDiskTable(disks, leftInner, leftInner >= 50).Lines()
	} else {
		diskLines = []string{ui.Muted("Unavailable")}
	}
	var netLines []string
	if ifacesErr == nil {
		netLines = buildNetworkInterfacesTable(ifaces, rightInner).Lines()
		if hiddenIfaces > 0 {
			netLines = append(netLines, ui.Muted(fmt.Sprintf("+%d inactive hidden (--all-interfaces)", hiddenIfaces)))
		}
	} else {
		netLines = []string{ui.Muted("Unavailable")}
	}
	diskLines, netLines = ui.EqualizeHeight(diskLines, netLines)
	row2 := ui.SideBySide(
		ui.Box("Disk Mounts", diskLines, leftW),
		ui.Box("Network Interfaces", netLines, rightW),
		leftW,
		gap,
	)
	ui.WriteLines(out, row2)

	// Row 3: Top Processes (CPU) | Top Processes (Memory)
	var cpuLines []string
	if cpuErr == nil {
		cpuLines = buildProcessTable(cpuProcs, "CPU%", false, leftInner).Lines()
	} else {
		cpuLines = []string{ui.Muted("Unavailable")}
	}
	var memLines []string
	if memErr == nil {
		memLines = buildProcessTable(memProcs, "MEM%", true, rightInner).Lines()
	} else {
		memLines = []string{ui.Muted("Unavailable")}
	}
	cpuLines, memLines = ui.EqualizeHeight(cpuLines, memLines)
	row3 := ui.SideBySide(
		ui.Box("Top Processes (CPU)", cpuLines, leftW),
		ui.Box("Top Processes (Memory)", memLines, rightW),
		leftW,
		gap,
	)
	ui.WriteLines(out, row3)
}

func renderStacked(
	out io.Writer,
	width int,
	distro, kernel, memTotal, memUsed string,
	gpu system.GPUInfo,
	disks []system.DiskInfo, disksErr error,
	ifaces []system.NetworkInterface, hiddenIfaces int, ifacesErr error,
	cpuProcs []system.Process, cpuErr error,
	memProcs []system.Process, memErr error,
) {
	secWidth := width
	if secWidth > 80 {
		secWidth = 80
	}

	fmt.Fprintln(out, ui.SectionHeader("System", secWidth))
	ui.WriteLines(out, ui.RenderKV(buildSystemKV(distro, kernel, memTotal, memUsed, gpu, 10), secWidth))

	fmt.Fprintln(out)
	fmt.Fprintln(out, ui.SectionHeader("GPU", secWidth))
	ui.WriteLines(out, ui.RenderKV(buildGPUKV(gpu, 10), secWidth))

	if disksErr == nil {
		fmt.Fprintln(out)
		fmt.Fprintln(out, ui.SectionHeader("Disk Mounts", secWidth))
		buildDiskTable(disks, secWidth, secWidth >= 62).Render(out)
	}

	if ifacesErr == nil {
		fmt.Fprintln(out)
		fmt.Fprintln(out, ui.SectionHeader("Network Interfaces", secWidth))
		buildNetworkInterfacesTable(ifaces, secWidth).Render(out)
		if hiddenIfaces > 0 {
			fmt.Fprintln(out, ui.Muted(fmt.Sprintf("%d inactive interfaces hidden (use --all-interfaces to show)", hiddenIfaces)))
		}
	}

	if cpuErr == nil {
		fmt.Fprintln(out)
		fmt.Fprintln(out, ui.SectionHeader("Top Processes (CPU)", secWidth))
		buildProcessTable(cpuProcs, "CPU%", false, secWidth).Render(out)
	}

	if memErr == nil {
		fmt.Fprintln(out)
		fmt.Fprintln(out, ui.SectionHeader("Top Processes (Memory)", secWidth))
		buildProcessTable(memProcs, "MEM%", true, secWidth).Render(out)
	}
}

func init() {
	allCmd.Flags().BoolVarP(&allShowAllIfaces, "all-interfaces", "a", false, "Show inactive and zero-traffic network interfaces")
	rootCmd.AddCommand(allCmd)
}
