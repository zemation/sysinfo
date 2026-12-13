package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/zemation/sysinfo/system"
	"github.com/zemation/sysinfo/ui"
)

func buildDiskTable(disks []system.DiskInfo, maxWidth int, includeBar bool) *ui.Table {
	cols := []ui.Column{
		{Header: "MOUNT", Align: ui.AlignLeft, MinWidth: 5, Flex: true},
		{Header: "TOTAL", Align: ui.AlignRight},
		{Header: "USED", Align: ui.AlignRight},
		{Header: "FREE", Align: ui.AlignRight},
	}
	if includeBar {
		cols = append(cols, ui.Column{Header: "USE%", Align: ui.AlignLeft})
	} else {
		cols = append(cols, ui.Column{Header: "USE%", Align: ui.AlignRight})
	}

	rows := make([][]string, 0, len(disks))
	for _, d := range disks {
		var useCell string
		if includeBar {
			useCell = ui.FormatPercentBar(d.Percent, 10, 70, 90)
		} else {
			useCell = ui.ColorPercentString(d.Percent, 70, 90)
		}
		rows = append(rows, []string{
			ui.BoldWhite(d.Mount),
			d.Total,
			d.Used,
			d.Free,
			useCell,
		})
	}

	return &ui.Table{
		Columns:       cols,
		Rows:          rows,
		MaxTotalWidth: maxWidth,
	}
}

var diskCmd = &cobra.Command{
	Use:   "disk",
	Short: "Show disk usage per mount point",
	Run: func(cmd *cobra.Command, args []string) {
		out := cmd.OutOrStdout()
		disks, err := system.GetDiskMounts()
		if err != nil {
			fmt.Fprintln(out, "Error:", err)
			return
		}
		if jsonOutput {
			b, _ := json.MarshalIndent(disks, "", "  ")
			fmt.Fprintln(out, string(b))
			return
		}
		width := ui.TerminalWidth()
		tbl := buildDiskTable(disks, width, width >= 62)
		tbl.Render(out)
	},
}

func init() {
	rootCmd.AddCommand(diskCmd)
}
