package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/zemation/sysinfo/system"
	"github.com/zemation/sysinfo/ui"
)

var count int

func buildProcessTable(procs []system.Process, metricHeader string, byMemory bool, maxWidth int) *ui.Table {
	cols := []ui.Column{
		{Header: "PID", Align: ui.AlignRight, MinWidth: 5},
		{Header: metricHeader, Align: ui.AlignRight, MinWidth: 5},
		{Header: "COMMAND", Align: ui.AlignLeft, MinWidth: 10, Flex: true},
	}

	rows := make([][]string, 0, len(procs))
	for _, p := range procs {
		metric := p.CPU
		if byMemory {
			metric = p.Memory
		}
		rows = append(rows, []string{
			ui.Muted(p.PID),
			ui.ColorPercentString(metric, 70, 90),
			p.Command,
		})
	}

	return &ui.Table{
		Columns:       cols,
		Rows:          rows,
		MaxTotalWidth: maxWidth,
	}
}

var processesCmd = &cobra.Command{
	Use:   "processes",
	Short: "Show top processes by resource usage",
}

var processesCPUCmd = &cobra.Command{
	Use:   "cpu",
	Short: "Show top processes by CPU usage",
	Run: func(cmd *cobra.Command, args []string) {
		out := cmd.OutOrStdout()
		procs, err := system.GetTopProcessesByCPU(count)
		if err != nil {
			fmt.Fprintln(out, "Error:", err)
			return
		}
		if jsonOutput {
			b, _ := json.MarshalIndent(procs, "", "  ")
			fmt.Fprintln(out, string(b))
			return
		}
		tbl := buildProcessTable(procs, "CPU%", false, ui.TerminalWidth())
		tbl.Render(out)
	},
}

var processesMemCmd = &cobra.Command{
	Use:   "memory",
	Short: "Show top processes by memory usage",
	Run: func(cmd *cobra.Command, args []string) {
		out := cmd.OutOrStdout()
		procs, err := system.GetTopProcessesByMemory(count)
		if err != nil {
			fmt.Fprintln(out, "Error:", err)
			return
		}
		if jsonOutput {
			b, _ := json.MarshalIndent(procs, "", "  ")
			fmt.Fprintln(out, string(b))
			return
		}
		tbl := buildProcessTable(procs, "MEM%", true, ui.TerminalWidth())
		tbl.Render(out)
	},
}

func init() {
	processesCmd.AddCommand(processesCPUCmd)
	processesCmd.AddCommand(processesMemCmd)
	rootCmd.AddCommand(processesCmd)
	processesCmd.PersistentFlags().IntVarP(&count, "count", "c", 5, "Number of processes to show")
}
