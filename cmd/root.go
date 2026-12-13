package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/zemation/sysinfo/system"
	"github.com/zemation/sysinfo/ui"
)

type SystemInfo struct {
	Host     string `json:"host"`
	IP       string `json:"ip"`
	OS       string `json:"os"`
	Kernel   string `json:"kernel"`
	Arch     string `json:"arch"`
	CPU      string `json:"cpu"`
	MemTotal string `json:"mem_total"`
	MemUsed  string `json:"mem_used"`
	Disk     string `json:"disk"`
	Uptime   string `json:"uptime"`
	Load     string `json:"load"`
	GPU      string `json:"gpu"`
}

var (
	jsonOutput    bool
	noColorFlag   bool
	watchMode     bool
	watchInterval int
)

func buildSystemKV(distro, kernel, memTotal, memUsed string, gpu system.GPUInfo, barWidth int) []ui.KVItem {
	return []ui.KVItem{
		{Key: "Host", Value: ui.BoldWhite(system.GetHostname())},
		{Key: "IP", Value: ui.StyleValue(system.GetIPAddress())},
		{Key: "OS", Value: ui.StyleValue(distro)},
		{Key: "Kernel", Value: ui.StyleValue(kernel)},
		{Key: "Arch", Value: ui.StyleValue(system.GetArch())},
		{Key: "CPU", Value: ui.StyleValue(system.GetCPU())},
		{Key: "Memory", Value: ui.FormatUsageBar(memUsed, memTotal, barWidth, 70, 90)},
		{Key: "Disk", Value: ui.FormatDiskSummary(system.GetDisk(), barWidth, 70, 90)},
		{Key: "Uptime", Value: ui.StyleValue(system.GetUptime())},
		{Key: "Load", Value: ui.StyleValue(system.GetLoadAverage())},
		{Key: "GPU", Value: ui.StyleValue(gpu.Name)},
	}
}

var rootCmd = &cobra.Command{
	Use:   "sysinfo",
	Short: "A lightweight system information tool",
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if noColorFlag {
			ui.NoColor = true
			system.NoColor = true
		}

		if !watchMode || cmd.Run == nil {
			return
		}
		origRun := cmd.Run
		cmd.Run = func(c *cobra.Command, a []string) {
			interval := time.Duration(watchInterval) * time.Second
			if interval < time.Second {
				interval = 2 * time.Second
			}

			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
			defer signal.Stop(sigCh)

			ticker := time.NewTicker(interval)
			defer ticker.Stop()

			interactive := ui.IsTerminal() && !jsonOutput
			if interactive {
				// Switch to alternate screen buffer and hide cursor
				fmt.Fprint(os.Stdout, "\033[?1049h\033[?25l")
				defer fmt.Fprint(os.Stdout, "\033[?25h\033[?1049l")
			}

			origOut := c.OutOrStdout()
			defer c.SetOut(origOut)

			for {
				if interactive {
					var contentBuf bytes.Buffer
					c.SetOut(&contentBuf)
					origRun(c, a)

					width := ui.TerminalWidth()
					var frame bytes.Buffer
					frame.WriteString("\033[H")
					frame.WriteString(ui.FormatWatchHeader(c.CommandPath(), int(interval.Seconds()), time.Now().Format("15:04:05"), width))
					frame.WriteString("\033[K\n")
					frame.WriteString(ui.Muted(strings.Repeat("─", width)))
					frame.WriteString("\033[K\n\033[K\n")

					rawLines := strings.Split(strings.TrimRight(contentBuf.String(), "\n"), "\n")
					for _, line := range rawLines {
						frame.WriteString(line)
						frame.WriteString("\033[K\n")
					}
					frame.WriteString("\033[J")
					_, _ = os.Stdout.Write(frame.Bytes())
				} else {
					origRun(c, a)
				}

				select {
				case <-sigCh:
					return
				case <-ticker.C:
				}
			}
		}
	},
	Run: func(cmd *cobra.Command, args []string) {
		out := cmd.OutOrStdout()
		distro, kernel := system.GetOSInfo()
		memTotal, memUsed := system.GetMemory()
		gpu := system.GetGPUInfo()

		if jsonOutput {
			info := SystemInfo{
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
			}
			b, _ := json.MarshalIndent(info, "", "  ")
			fmt.Fprintln(out, string(b))
			return
		}

		width := ui.TerminalWidth()
		barWidth := 10
		if width < 60 {
			barWidth = 8
		}
		kvItems := buildSystemKV(distro, kernel, memTotal, memUsed, gpu, barWidth)

		if ui.IsTerminal() && width >= 74 {
			logo, logoW := ui.OSLogo()
			infoWidth := width - logoW - 3
			infoLines := ui.RenderKV(kvItems, infoWidth)
			combined := ui.SideBySide(logo, infoLines, logoW, 3)
			ui.WriteLines(out, combined)
			return
		}

		ui.WriteLines(out, ui.RenderKV(kvItems, width))
	},
}

func Execute() {
	cobra.CheckErr(rootCmd.Execute())
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&jsonOutput, "json", "j", false, "Output as JSON")
	rootCmd.PersistentFlags().BoolVar(&noColorFlag, "no-color", false, "Disable ANSI color output")
	rootCmd.PersistentFlags().BoolVarP(&watchMode, "watch", "w", false, "Continuously refresh output")
	rootCmd.PersistentFlags().IntVarP(&watchInterval, "interval", "i", 2, "Refresh interval in seconds when using --watch")
}
