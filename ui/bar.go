package ui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ProgressBar renders a colored Unicode block progress bar of the given width.
func ProgressBar(percent float64, width int, warn, danger float64) string {
	if width < 4 {
		width = 10
	}
	clamped := percent
	if clamped < 0 {
		clamped = 0
	}
	if clamped > 100 {
		clamped = 100
	}

	filled := int(math.Round((clamped / 100.0) * float64(width)))
	if filled > width {
		filled = width
	}
	empty := width - filled

	filledStr := strings.Repeat("█", filled)
	emptyStr := strings.Repeat("░", empty)

	coloredFilled := ColorPercent(clamped, filledStr, warn, danger)
	coloredEmpty := Muted(emptyStr)

	return Muted("[") + coloredFilled + coloredEmpty + Muted("]")
}

// ParsePercent parses strings like "90%", "12.3%", or "2 %".
func ParsePercent(s string) (float64, bool) {
	clean := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "%"))
	if clean == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(clean, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// NormalizePercent removes extraneous spaces before "%" (e.g. "2 %" -> "2%").
func NormalizePercent(s string) string {
	trimmed := strings.TrimSpace(s)
	if strings.HasSuffix(trimmed, "%") {
		num := strings.TrimSpace(strings.TrimSuffix(trimmed, "%"))
		return num + "%"
	}
	return trimmed
}

// ParseSizeBytes parses human-readable byte sizes such as "19.6 GB", "12227 MiB", "512 KB", "0 B".
func ParseSizeBytes(s string) (float64, bool) {
	fields := strings.Fields(strings.TrimSpace(s))
	if len(fields) == 0 {
		return 0, false
	}
	numStr := fields[0]
	unit := ""
	if len(fields) >= 2 {
		unit = strings.ToUpper(fields[1])
	}

	val, err := strconv.ParseFloat(numStr, 64)
	if err != nil {
		return 0, false
	}

	switch unit {
	case "", "B":
		return val, true
	case "KB", "KIB", "K":
		return val * 1024, true
	case "MB", "MIB", "M":
		return val * 1024 * 1024, true
	case "GB", "GIB", "G":
		return val * 1024 * 1024 * 1024, true
	case "TB", "TIB", "T":
		return val * 1024 * 1024 * 1024 * 1024, true
	default:
		return 0, false
	}
}

// NormalizeSize formats MiB/MB/GB strings consistently (e.g., "12227 MiB" -> "11.9 GB").
func NormalizeSize(s string) string {
	bytes, ok := ParseSizeBytes(s)
	if !ok {
		return strings.TrimSpace(s)
	}
	const (
		kb = 1024.0
		mb = 1024.0 * kb
		gb = 1024.0 * mb
		tb = 1024.0 * gb
	)
	switch {
	case bytes >= tb:
		return fmt.Sprintf("%.1f TB", bytes/tb)
	case bytes >= gb:
		return fmt.Sprintf("%.1f GB", bytes/gb)
	case bytes >= mb:
		return fmt.Sprintf("%.0f MB", bytes/mb)
	case bytes >= kb:
		return fmt.Sprintf("%.1f KB", bytes/kb)
	default:
		return fmt.Sprintf("%.0f B", bytes)
	}
}

// FormatUsageBar builds a visual bar + percentage + used/total string.
func FormatUsageBar(usedStr, totalStr string, barWidth int, warn, danger float64) string {
	usedB, okU := ParseSizeBytes(usedStr)
	totalB, okT := ParseSizeBytes(totalStr)
	if !okU || !okT || totalB <= 0 {
		return StyleValue(fmt.Sprintf("%s / %s", usedStr, totalStr))
	}
	pct := (usedB / totalB) * 100.0
	pctStr := fmt.Sprintf("%.0f%%", pct)
	normUsed := NormalizeSize(usedStr)
	normTotal := NormalizeSize(totalStr)
	return fmt.Sprintf("%s %s  %s",
		ProgressBar(pct, barWidth, warn, danger),
		ColorPercent(pct, PadLeft(pctStr, 4), warn, danger),
		Muted(fmt.Sprintf("(%s / %s)", normUsed, normTotal)),
	)
}

// FormatDiskSummary parses "838.9 GB / 930.9 GB" and formats it with a progress bar.
func FormatDiskSummary(diskStr string, barWidth int, warn, danger float64) string {
	parts := strings.Split(diskStr, "/")
	if len(parts) != 2 {
		return StyleValue(diskStr)
	}
	return FormatUsageBar(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), barWidth, warn, danger)
}

// FormatPercentBar builds a visual bar + percentage for standalone percentages like GPU utilization.
func FormatPercentBar(pctStr string, barWidth int, warn, danger float64) string {
	norm := NormalizePercent(pctStr)
	pct, ok := ParsePercent(norm)
	if !ok {
		return StyleValue(pctStr)
	}
	return fmt.Sprintf("%s %s",
		ProgressBar(pct, barWidth, warn, danger),
		ColorPercent(pct, PadLeft(norm, 4), warn, danger),
	)
}
