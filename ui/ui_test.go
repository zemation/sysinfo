package ui

import (
	"strings"
	"testing"
)

func TestVisibleLenAndStripANSI(t *testing.T) {
	colored := "\033[1m\033[36mHello\033[0m \033[32m90%\033[0m"
	if got := StripANSI(colored); got != "Hello 90%" {
		t.Fatalf("StripANSI() = %q, want %q", got, "Hello 90%")
	}
	if got := VisibleLen(colored); got != 9 {
		t.Fatalf("VisibleLen() = %d, want 9", got)
	}
	if got := VisibleLen("████░░"); got != 6 {
		t.Fatalf("VisibleLen(blocks) = %d, want 6", got)
	}
}

func TestTruncateANSI(t *testing.T) {
	colored := "\033[36mBluetooth Network Connection\033[0m"
	got := TruncateANSI(colored, 12)
	if VisibleLen(got) != 12 {
		t.Fatalf("VisibleLen(TruncateANSI) = %d, want 12 (got %q)", VisibleLen(got), got)
	}
	if !strings.HasSuffix(StripANSI(got), "…") {
		t.Fatalf("expected ellipsis suffix, got %q", StripANSI(got))
	}
}

func TestSizeAndPercentNormalization(t *testing.T) {
	if got := NormalizePercent("2 %"); got != "2%" {
		t.Fatalf("NormalizePercent(%q) = %q, want %q", "2 %", got, "2%")
	}
	if got := NormalizeSize("12227 MiB"); got != "11.9 GB" {
		t.Fatalf("NormalizeSize(%q) = %q, want %q", "12227 MiB", got, "11.9 GB")
	}
	if got := NormalizeSize("2945 MiB"); got != "2.9 GB" {
		t.Fatalf("NormalizeSize(%q) = %q, want %q", "2945 MiB", got, "2.9 GB")
	}
}

func TestProgressBarWidth(t *testing.T) {
	NoColor = true
	defer func() { NoColor = false }()

	bar := ProgressBar(50, 10, 70, 90)
	if got := VisibleLen(bar); got != 12 { // [ + 10 chars + ]
		t.Fatalf("VisibleLen(ProgressBar) = %d, want 12 (got %q)", got, bar)
	}
	if bar != "[█████░░░░░]" {
		t.Fatalf("ProgressBar(50, 10) = %q, want %q", bar, "[█████░░░░░]")
	}
}

func TestTableDynamicWidthsAndShrink(t *testing.T) {
	NoColor = true
	defer func() { NoColor = false }()

	tbl := &Table{
		Columns: []Column{
			{Header: "INTERFACE", Align: AlignLeft, MinWidth: 9, Flex: true},
			{Header: "IP", Align: AlignLeft},
			{Header: "RX", Align: AlignRight},
		},
		Rows: [][]string{
			{"Bluetooth Network Connection", "192.168.0.16", "30.8 GB"},
			{"Ethernet", "10.0.0.1", "0 B"},
		},
		MaxTotalWidth: 36,
	}

	lines := tbl.Lines()
	if len(lines) != 4 {
		t.Fatalf("expected 4 lines, got %d", len(lines))
	}
	for idx, line := range lines {
		if VisibleLen(line) > 36 {
			t.Fatalf("line %d exceeds MaxTotalWidth 36: len=%d (%q)", idx, VisibleLen(line), line)
		}
	}
	if !strings.Contains(lines[2], "…") {
		t.Fatalf("expected long interface name to be truncated with ellipsis, got %q", lines[2])
	}
}

func TestBoxAndSideBySideExactWidth(t *testing.T) {
	NoColor = true
	defer func() { NoColor = false }()

	left, right := EqualizeHeight([]string{"line 1", "line 2"}, []string{"only 1"})
	leftBox := Box("Left", left, 24)
	rightBox := Box("Right", right, 24)
	combined := SideBySide(leftBox, rightBox, 24, 2)

	if len(combined) != 4 {
		t.Fatalf("expected 4 rows, got %d", len(combined))
	}
	for i, line := range combined {
		if got := VisibleLen(line); got != 50 {
			t.Fatalf("row %d width = %d, want 50 (%q)", i, got, line)
		}
	}
}
