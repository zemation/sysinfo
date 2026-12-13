package cmd

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/zemation/sysinfo/system"
	"github.com/zemation/sysinfo/ui"
)

var (
	showAllIfaces    bool
	portProtoFilter  string
	portSearchFilter string
)

func isInactiveInterface(iface system.NetworkInterface) bool {
	noTraffic := strings.EqualFold(strings.TrimSpace(iface.RX), "0 B") &&
		strings.EqualFold(strings.TrimSpace(iface.TX), "0 B")
	if !noTraffic {
		return false
	}
	ip := strings.TrimSpace(iface.IP)
	return ip == "" || ip == "n/a" || ip == "127.0.0.1" || strings.HasPrefix(ip, "169.254.")
}

func filterNetworkInterfaces(ifaces []system.NetworkInterface, showAll bool) ([]system.NetworkInterface, int) {
	if showAll || len(ifaces) == 0 {
		return ifaces, 0
	}
	active := make([]system.NetworkInterface, 0, len(ifaces))
	hidden := 0
	for _, iface := range ifaces {
		if isInactiveInterface(iface) {
			hidden++
			continue
		}
		active = append(active, iface)
	}
	if len(active) == 0 {
		return ifaces, 0
	}
	return active, hidden
}

func buildNetworkInterfacesTable(ifaces []system.NetworkInterface, maxWidth int) *ui.Table {
	cols := []ui.Column{
		{Header: "INTERFACE", Align: ui.AlignLeft, MinWidth: 9, Flex: true},
		{Header: "IP", Align: ui.AlignLeft, MinWidth: 7},
		{Header: "RX", Align: ui.AlignRight, MinWidth: 5},
		{Header: "TX", Align: ui.AlignRight, MinWidth: 5},
	}

	rows := make([][]string, 0, len(ifaces))
	for _, i := range ifaces {
		ipCell := i.IP
		if ipCell == "n/a" || strings.HasPrefix(ipCell, "169.254.") {
			ipCell = ui.Muted(ipCell)
		}
		rows = append(rows, []string{
			ui.BoldWhite(i.Name),
			ipCell,
			ui.StyleValue(i.RX),
			ui.StyleValue(i.TX),
		})
	}

	return &ui.Table{
		Columns:       cols,
		Rows:          rows,
		MaxTotalWidth: maxWidth,
	}
}

func sortAndFilterPorts(ports []system.PortInfo, protoFilter, searchFilter string) []system.PortInfo {
	proto := strings.ToUpper(strings.TrimSpace(protoFilter))
	query := strings.ToLower(strings.TrimSpace(searchFilter))

	filtered := make([]system.PortInfo, 0, len(ports))
	for _, p := range ports {
		if proto != "" && strings.ToUpper(p.Proto) != proto {
			continue
		}
		if query != "" {
			match := strings.Contains(strings.ToLower(p.Port), query) ||
				strings.Contains(strings.ToLower(p.PID), query) ||
				strings.Contains(strings.ToLower(p.Command), query)
			if !match {
				continue
			}
		}
		filtered = append(filtered, p)
	}

	sort.Slice(filtered, func(i, j int) bool {
		pi, errI := strconv.Atoi(filtered[i].Port)
		pj, errJ := strconv.Atoi(filtered[j].Port)
		if errI == nil && errJ == nil && pi != pj {
			return pi < pj
		}
		if filtered[i].Port != filtered[j].Port {
			return filtered[i].Port < filtered[j].Port
		}
		return filtered[i].Proto < filtered[j].Proto
	})

	return filtered
}

var networkCmd = &cobra.Command{
	Use:   "network",
	Short: "Show network information",
}

var networkInterfacesCmd = &cobra.Command{
	Use:   "interfaces",
	Short: "Show network interfaces and traffic stats",
	Run: func(cmd *cobra.Command, args []string) {
		out := cmd.OutOrStdout()
		ifaces, err := system.GetNetworkInterfaces()
		if err != nil {
			fmt.Fprintln(out, "Error:", err)
			return
		}
		shown, hidden := filterNetworkInterfaces(ifaces, showAllIfaces)
		if jsonOutput {
			b, _ := json.MarshalIndent(shown, "", "  ")
			fmt.Fprintln(out, string(b))
			return
		}
		tbl := buildNetworkInterfacesTable(shown, ui.TerminalWidth())
		tbl.Render(out)
		if hidden > 0 {
			plural := "interfaces"
			if hidden == 1 {
				plural = "interface"
			}
			fmt.Fprintln(out, ui.Muted(fmt.Sprintf("%d inactive %s hidden (use --all to show)", hidden, plural)))
		}
	},
}

var networkPortsCmd = &cobra.Command{
	Use:   "ports",
	Short: "Show listening ports and owning processes",
	Run: func(cmd *cobra.Command, args []string) {
		out := cmd.OutOrStdout()
		ports, err := system.GetListeningPorts()
		if err != nil {
			fmt.Fprintln(out, "Error:", err)
			return
		}
		total := len(ports)
		filtered := sortAndFilterPorts(ports, portProtoFilter, portSearchFilter)
		if jsonOutput {
			b, _ := json.MarshalIndent(filtered, "", "  ")
			fmt.Fprintln(out, string(b))
			return
		}
		if len(filtered) == 0 {
			fmt.Fprintln(out, ui.Muted("No matching listening ports found."))
			return
		}

		cols := []ui.Column{
			{Header: "PORT", Align: ui.AlignRight, MinWidth: 5},
			{Header: "PROTO", Align: ui.AlignLeft, MinWidth: 5},
			{Header: "STATE", Align: ui.AlignLeft, MinWidth: 6},
			{Header: "PID", Align: ui.AlignRight, MinWidth: 5},
			{Header: "COMMAND", Align: ui.AlignLeft, MinWidth: 10, Flex: true},
		}
		rows := make([][]string, 0, len(filtered))
		for _, p := range filtered {
			rows = append(rows, []string{
				ui.BoldWhite(p.Port),
				ui.ProtoBadge(p.Proto),
				ui.StateBadge(p.State),
				ui.StyleValue(p.PID),
				ui.StyleValue(p.Command),
			})
		}
		tbl := &ui.Table{
			Columns:       cols,
			Rows:          rows,
			MaxTotalWidth: ui.TerminalWidth(),
		}
		tbl.Render(out)

		if len(filtered) != total {
			fmt.Fprintln(out, ui.Muted(fmt.Sprintf("Showing %d of %d listening ports", len(filtered), total)))
		} else {
			fmt.Fprintln(out, ui.Muted(fmt.Sprintf("%d listening ports", total)))
		}
	},
}

func init() {
	networkInterfacesCmd.Flags().BoolVarP(&showAllIfaces, "all", "a", false, "Show inactive and zero-traffic interfaces")
	networkPortsCmd.Flags().StringVarP(&portProtoFilter, "proto", "p", "", "Filter by protocol (tcp or udp)")
	networkPortsCmd.Flags().StringVarP(&portSearchFilter, "filter", "f", "", "Filter by port, PID, or command name")
	networkCmd.AddCommand(networkInterfacesCmd)
	networkCmd.AddCommand(networkPortsCmd)
	rootCmd.AddCommand(networkCmd)
}
