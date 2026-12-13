package ui

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/term"
)

const (
	Reset       = "\033[0m"
	BoldCode    = "\033[1m"
	DimCode     = "\033[2m"
	RedCode     = "\033[31m"
	GreenCode   = "\033[32m"
	YellowCode  = "\033[33m"
	BlueCode    = "\033[34m"
	MagentaCode = "\033[35m"
	CyanCode    = "\033[36m"
	GrayCode    = "\033[90m"
	WhiteCode   = "\033[97m"
)

// NoColor disables ANSI color output when set via --no-color.
var NoColor bool

// IsTerminal reports whether stdout is attached to an interactive terminal.
func IsTerminal() bool {
	return term.IsTerminal(int(os.Stdout.Fd()))
}

// ColorEnabled reports whether ANSI styling should be emitted.
func ColorEnabled() bool {
	if NoColor || os.Getenv("NO_COLOR") != "" {
		return false
	}
	return IsTerminal()
}

// TerminalWidth returns the current terminal width in columns, defaulting to 80.
func TerminalWidth() int {
	if !IsTerminal() {
		return 80
	}
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w <= 0 {
		return 80
	}
	return w
}

func wrap(code, text string) string {
	if !ColorEnabled() || text == "" {
		return text
	}
	return code + text + Reset
}

func Bold(s string) string        { return wrap(BoldCode, s) }
func Dim(s string) string         { return wrap(DimCode, s) }
func Muted(s string) string       { return wrap(GrayCode, s) }
func Accent(s string) string      { return wrap(BoldCode+CyanCode, s) }
func Label(s string) string       { return wrap(CyanCode, s) }
func Value(s string) string       { return wrap(WhiteCode, s) }
func Green(s string) string       { return wrap(GreenCode, s) }
func Yellow(s string) string      { return wrap(YellowCode, s) }
func Red(s string) string         { return wrap(RedCode, s) }
func Blue(s string) string        { return wrap(BlueCode, s) }
func Magenta(s string) string     { return wrap(MagentaCode, s) }
func BoldWhite(s string) string   { return wrap(BoldCode+WhiteCode, s) }
func BoldGreen(s string) string   { return wrap(BoldCode+GreenCode, s) }
func BoldYellow(s string) string  { return wrap(BoldCode+YellowCode, s) }
func BoldRed(s string) string     { return wrap(BoldCode+RedCode, s) }

// StyleValue dims empty/placeholder values like "n/a", "unknown", "?", or "0 B".
func StyleValue(s string) string {
	trimmed := strings.TrimSpace(s)
	switch strings.ToLower(trimmed) {
	case "", "n/a", "n/a (windows)", "unknown", "?", "0 b", "no gpu detected":
		return Muted(s)
	default:
		return s
	}
}

// ColorPercent colors text according to warn/danger thresholds.
func ColorPercent(pct float64, text string, warn, danger float64) string {
	switch {
	case pct >= danger:
		return BoldRed(text)
	case pct >= warn:
		return BoldYellow(text)
	default:
		return Green(text)
	}
}

// ColorPercentString parses a percentage string like "85%" or "2 %" and colors it.
func ColorPercentString(value string, warn, danger float64) string {
	normalized := NormalizePercent(value)
	pct, ok := ParsePercent(normalized)
	if !ok {
		return StyleValue(value)
	}
	return ColorPercent(pct, normalized, warn, danger)
}

// ProtoBadge styles TCP/UDP protocol names distinctly.
func ProtoBadge(proto string) string {
	switch strings.ToUpper(strings.TrimSpace(proto)) {
	case "TCP":
		return wrap(CyanCode, "TCP")
	case "UDP":
		return wrap(MagentaCode, "UDP")
	default:
		return proto
	}
}

// StateBadge styles socket states like LISTEN.
func StateBadge(state string) string {
	if strings.EqualFold(strings.TrimSpace(state), "LISTEN") {
		return Green("LISTEN")
	}
	return StyleValue(state)
}

// SectionHeader renders a clean styled section rule: ── Title ──────────
func SectionHeader(title string, width int) string {
	if width < 20 {
		width = 60
	}
	prefix := "── "
	titleStr := Accent(title)
	used := utf8.RuneCountInString(prefix) + utf8.RuneCountInString(title) + 1
	rem := width - used
	if rem < 3 {
		rem = 3
	}
	return Muted(prefix) + titleStr + " " + Muted(strings.Repeat("─", rem))
}

// StripANSI removes ANSI CSI escape sequences from s.
func StripANSI(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	inEsc := false
	for i := 0; i < len(s); i++ {
		if !inEsc {
			if s[i] == '\033' && i+1 < len(s) && s[i+1] == '[' {
				inEsc = true
				i++
				continue
			}
			b.WriteByte(s[i])
		} else {
			if (s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= 'a' && s[i] <= 'z') {
				inEsc = false
			}
		}
	}
	return b.String()
}

// VisibleLen returns the display width (rune count) of s excluding ANSI codes.
func VisibleLen(s string) int {
	return utf8.RuneCountInString(StripANSI(s))
}

// TruncatePlain shortens a plain (non-ANSI) string to fit maxWidth display runes.
func TruncatePlain(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= maxWidth {
		return s
	}
	if maxWidth == 1 {
		return "…"
	}
	return string(runes[:maxWidth-1]) + "…"
}

// TruncateANSI shortens a possibly ANSI-styled string to fit maxWidth visible runes.
func TruncateANSI(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if VisibleLen(s) <= maxWidth {
		return s
	}
	if maxWidth == 1 {
		return "…"
	}

	var b strings.Builder
	visible := 0
	hasANSI := false
	target := maxWidth - 1

	for i := 0; i < len(s); {
		if s[i] == '\033' && i+1 < len(s) && s[i+1] == '[' {
			hasANSI = true
			j := i + 2
			for j < len(s) && !((s[j] >= 'A' && s[j] <= 'Z') || (s[j] >= 'a' && s[j] <= 'z')) {
				j++
			}
			if j < len(s) {
				j++
			}
			b.WriteString(s[i:j])
			i = j
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if visible >= target {
			break
		}
		b.WriteRune(r)
		visible++
		i += size
	}
	b.WriteRune('…')
	if hasANSI {
		b.WriteString(Reset)
	}
	return b.String()
}

// PadRight pads s with trailing spaces to reach width visible columns.
func PadRight(s string, width int) string {
	v := VisibleLen(s)
	if v >= width {
		return s
	}
	return s + strings.Repeat(" ", width-v)
}

// PadLeft pads s with leading spaces to reach width visible columns.
func PadLeft(s string, width int) string {
	v := VisibleLen(s)
	if v >= width {
		return s
	}
	return strings.Repeat(" ", width-v) + s
}

// FormatWatchHeader returns the compact banner displayed at the top of --watch frames.
func FormatWatchHeader(cmdPath string, intervalSec int, timestamp string, width int) string {
	left := fmt.Sprintf("%s  %s", Accent(cmdPath), Muted(fmt.Sprintf("every %ds", intervalSec)))
	right := fmt.Sprintf("%s  %s", Muted(timestamp), Dim("Ctrl+C to exit"))
	gap := width - VisibleLen(left) - VisibleLen(right)
	if gap < 2 {
		return left + "  " + right
	}
	return left + strings.Repeat(" ", gap) + right
}
