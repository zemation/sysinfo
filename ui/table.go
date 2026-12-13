package ui

import (
	"io"
	"strings"
)

type Align int

const (
	AlignLeft Align = iota
	AlignRight
)

type Column struct {
	Header   string
	Align    Align
	MinWidth int
	MaxWidth int
	Flex     bool // Eligible to shrink first when fitting into MaxTotalWidth
}

type Table struct {
	Columns       []Column
	Rows          [][]string
	MaxTotalWidth int // 0 means unlimited
	Gutter        int // spaces between columns; defaults to 2
}

func (t *Table) Lines() []string {
	if len(t.Columns) == 0 {
		return nil
	}
	gutter := t.Gutter
	if gutter <= 0 {
		gutter = 2
	}

	widths := make([]int, len(t.Columns))
	for i, col := range t.Columns {
		w := VisibleLen(col.Header)
		if col.MinWidth > w {
			w = col.MinWidth
		}
		for _, row := range t.Rows {
			if i < len(row) {
				if cw := VisibleLen(row[i]); cw > w {
					w = cw
				}
			}
		}
		if col.MaxWidth > 0 && w > col.MaxWidth {
			w = col.MaxWidth
		}
		widths[i] = w
	}

	// Shrink flexible columns if table exceeds MaxTotalWidth
	if t.MaxTotalWidth > 0 {
		total := gutter * (len(widths) - 1)
		for _, w := range widths {
			total += w
		}

		if total > t.MaxTotalWidth {
			excess := total - t.MaxTotalWidth
			// First shrink columns marked Flex
			for pass := 0; pass < 2 && excess > 0; pass++ {
				for i, col := range t.Columns {
					if pass == 0 && !col.Flex {
						continue
					}
					floor := col.MinWidth
					if floor < 4 {
						floor = 4
					}
					if h := VisibleLen(col.Header); h > floor && pass == 0 {
						floor = h
					}
					if widths[i] > floor {
						canCut := widths[i] - floor
						if canCut > excess {
							canCut = excess
						}
						widths[i] -= canCut
						excess -= canCut
					}
					if excess == 0 {
						break
					}
				}
			}
		}
	}

	sep := strings.Repeat(" ", gutter)
	lines := make([]string, 0, len(t.Rows)+2)

	// Header row
	headerCells := make([]string, len(t.Columns))
	totalWidth := gutter * (len(widths) - 1)
	for i, col := range t.Columns {
		totalWidth += widths[i]
		text := TruncatePlain(col.Header, widths[i])
		styled := Bold(text)
		if col.Align == AlignRight {
			headerCells[i] = PadLeft(styled, widths[i])
		} else {
			headerCells[i] = PadRight(styled, widths[i])
		}
	}
	lines = append(lines, strings.Join(headerCells, sep))

	// Divider row
	lines = append(lines, Muted(strings.Repeat("─", totalWidth)))

	// Data rows
	for _, row := range t.Rows {
		cells := make([]string, len(t.Columns))
		for i, col := range t.Columns {
			cell := ""
			if i < len(row) {
				cell = row[i]
			}
			if VisibleLen(cell) > widths[i] {
				cell = TruncateANSI(cell, widths[i])
			}
			if col.Align == AlignRight {
				cells[i] = PadLeft(cell, widths[i])
			} else {
				cells[i] = PadRight(cell, widths[i])
			}
		}
		lines = append(lines, strings.Join(cells, sep))
	}

	return lines
}

func (t *Table) Render(w io.Writer) {
	for _, line := range t.Lines() {
		io.WriteString(w, line+"\n")
	}
}
