package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/zemation/sysinfo/system"
	"github.com/zemation/sysinfo/ui"
)

func buildGPUKV(gpu system.GPUInfo, barWidth int) []ui.KVItem {
	items := []ui.KVItem{
		{Key: "Name", Value: ui.BoldWhite(gpu.Name)},
		{Key: "Driver", Value: ui.StyleValue(gpu.DriverVersion)},
	}

	_, okU := ui.ParseSizeBytes(gpu.MemoryUsed)
	_, okT := ui.ParseSizeBytes(gpu.MemoryTotal)
	if okU && okT {
		items = append(items, ui.KVItem{
			Key:   "Memory",
			Value: ui.FormatUsageBar(gpu.MemoryUsed, gpu.MemoryTotal, barWidth, 70, 90),
		})
	} else {
		items = append(items,
			ui.KVItem{Key: "Memory Total", Value: ui.StyleValue(gpu.MemoryTotal)},
			ui.KVItem{Key: "Memory Used", Value: ui.StyleValue(gpu.MemoryUsed)},
		)
	}

	items = append(items, ui.KVItem{
		Key:   "Utilization",
		Value: ui.FormatPercentBar(gpu.Utilization, barWidth, 70, 90),
	})
	return items
}

var gpuCmd = &cobra.Command{
	Use:   "gpu",
	Short: "Show GPU details, driver version, memory, and utilization",
	Run: func(cmd *cobra.Command, args []string) {
		out := cmd.OutOrStdout()
		gpu := system.GetGPUInfo()
		if jsonOutput {
			b, _ := json.MarshalIndent(gpu, "", "  ")
			fmt.Fprintln(out, string(b))
			return
		}
		width := ui.TerminalWidth()
		lines := ui.RenderKV(buildGPUKV(gpu, 12), width)
		ui.WriteLines(out, lines)
	},
}

func init() {
	rootCmd.AddCommand(gpuCmd)
}
