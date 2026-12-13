package ui

import (
	"io"
	"strings"
)

type KVItem struct {
	Key   string
	Value string
}

// RenderKV formats aligned key-value lines with styled labels and optional width truncation.
func RenderKV(items []KVItem, maxWidth int) []string {
	keyWidth := 0
	for _, item := range items {
		if l := VisibleLen(item.Key); l > keyWidth {
			keyWidth = l
		}
	}

	lines := make([]string, 0, len(items))
	for _, item := range items {
		label := PadRight(Label(item.Key), keyWidth)
		val := item.Value
		if maxWidth > 0 {
			avail := maxWidth - keyWidth - 2
			if avail > 0 && VisibleLen(val) > avail {
				val = TruncateANSI(val, avail)
			}
		}
		lines = append(lines, label+"  "+val)
	}
	return lines
}

// Box wraps content lines inside a rounded Unicode border card of exact visible width.
func Box(title string, content []string, width int) []string {
	if width < 16 {
		width = 16
	}
	innerWidth := width - 4 // "│ " + content + " │"

	// Top border: ╭─ Title ─────╮
	var top string
	if title != "" {
		maxTitle := width - 6
		cleanTitle := TruncatePlain(title, maxTitle)
		styledTitle := Accent(cleanTitle)
		rem := width - 5 - VisibleLen(cleanTitle)
		if rem < 1 {
			rem = 1
		}
		top = Muted("╭─ ") + styledTitle + " " + Muted(strings.Repeat("─", rem)+"╮")
	} else {
		top = Muted("╭" + strings.Repeat("─", width-2) + "╮")
	}

	out := make([]string, 0, len(content)+2)
	out = append(out, top)

	for _, line := range content {
		if VisibleLen(line) > innerWidth {
			line = TruncateANSI(line, innerWidth)
		}
		padded := PadRight(line, innerWidth)
		out = append(out, Muted("│")+" "+padded+" "+Muted("│"))
	}

	out = append(out, Muted("╰"+strings.Repeat("─", width-2)+"╯"))
	return out
}

// EqualizeHeight pads the shorter slice with empty strings so two cards share the same height.
func EqualizeHeight(a, b []string) ([]string, []string) {
	maxLen := len(a)
	if len(b) > maxLen {
		maxLen = len(b)
	}
	outA := make([]string, maxLen)
	copy(outA, a)
	outB := make([]string, maxLen)
	copy(outB, b)
	return outA, outB
}

// SideBySide joins two equal-width line slices horizontally with gap spaces between them.
func SideBySide(left, right []string, leftWidth, gap int) []string {
	maxLen := len(left)
	if len(right) > maxLen {
		maxLen = len(right)
	}
	sep := strings.Repeat(" ", gap)
	out := make([]string, 0, maxLen)
	for i := 0; i < maxLen; i++ {
		l := ""
		if i < len(left) {
			l = left[i]
		}
		r := ""
		if i < len(right) {
			r = right[i]
		}
		out = append(out, PadRight(l, leftWidth)+sep+r)
	}
	return out
}

// WriteLines writes a slice of lines to w.
func WriteLines(w io.Writer, lines []string) {
	for _, line := range lines {
		io.WriteString(w, line+"\n")
	}
}
