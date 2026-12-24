package main

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Command-line tools show the tables of Markdown drawn with lines, as
//
//	┌──────┬───────┐
//	│ Rule │ Count │
//	├──────┼───────┤
//	│ One  │ 1,279 │
//	└──────┴───────┘
//
// and copying one from a terminal copies the drawing. The preview shows it
// as the table it was; the text itself stays as it is.

// previewText returns the Markdown the preview shows for a document's
// text: the tables drawn with lines outside its code blocks become
// Markdown's.
func previewText(text string) string {
	if !strings.ContainsAny(text, "┌╭╔┏") {
		return text
	}
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	fence, changed := "", false
	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if f := fenceOf(trimmed); fence != "" {
			if strings.HasPrefix(f, fence) && f == trimmed {
				fence = ""
			}
		} else if f != "" {
			fence = f
		} else if table, n := boxTable(lines[i:]); n > 0 {
			// Blank lines end the paragraph before it, and it.
			out = append(append(append(out, ""), table...), "")
			i += n - 1
			changed = true
			continue
		}
		out = append(out, lines[i])
	}
	if !changed {
		return text
	}
	return strings.Join(out, "\n")
}

// boxTable returns the Markdown of the table drawn at the start of lines,
// and how many of them it takes: 0 when they start with none.
func boxTable(lines []string) ([]string, int) {
	if !isBorder(lines[0], "┌╭╔┏", "┐╮╗┓") {
		return nil, 0
	}
	// The rows between two borders: a cell too long for its column goes
	// on in the rows below.
	groups := [][][]string{nil}
	cols, end := 0, 0
	for i, line := range lines[1:] {
		if isBorder(line, "└╰╚┗", "┘╯╝┛") {
			end = i + 2
			break
		}
		if isBorder(line, "├╠┣┝┠╞╟", "┤╣┫┥┨╡╢") {
			groups = append(groups, nil)
			continue
		}
		cells := boxCells(line)
		if cells == nil || cols > 0 && len(cells) != cols {
			return nil, 0
		}
		cols = len(cells)
		groups[len(groups)-1] = append(groups[len(groups)-1], cells)
	}
	if end == 0 || cols < 2 || len(groups) < 2 || len(groups[0]) == 0 {
		return nil, 0 // a box, or a drawing cut short
	}

	rows := [][]string{joinRows(groups[0])}
	if len(groups) == 2 {
		// A border only below the header: each line is a row, but one
		// that goes on with the row above, whose first cell is empty.
		for _, r := range groups[1] {
			if n := len(rows); r[0] == "" && n > 1 {
				rows[n-1] = joinRows([][]string{rows[n-1], r})
			} else {
				rows = append(rows, r)
			}
		}
	} else {
		for _, g := range groups[1:] {
			if len(g) > 0 {
				rows = append(rows, joinRows(g))
			}
		}
	}

	first := lines[0]
	indent := first[:len(first)-len(strings.TrimLeft(first, " \t"))]
	table := make([]string, 0, len(rows)+1)
	for i, r := range rows {
		var b strings.Builder
		b.WriteString(indent + "|")
		for _, cell := range r {
			b.WriteString(" " + strings.ReplaceAll(cell, "|", `\|`) + " |")
		}
		table = append(table, b.String())
		if i == 0 {
			table = append(table, indent+"|"+strings.Repeat(" --- |", cols))
		}
	}
	return table, end
}

// isBorder reports whether line is a border of a table, drawn only with
// lines, from a corner of left to one of right.
func isBorder(line, left, right string) bool {
	line = strings.TrimSpace(line)
	first, _ := utf8.DecodeRuneInString(line)
	last, _ := utf8.DecodeLastRuneInString(line)
	if line == "" || !strings.ContainsRune(left, first) || !strings.ContainsRune(right, last) {
		return false
	}
	for _, r := range line {
		if r < 0x2500 || r > 0x257F {
			return false
		}
	}
	return true
}

// oneBar makes the bars between cells the same.
var oneBar = strings.NewReplacer("┃", "│", "║", "│")

// boxCells returns the cells of a table's row, or nil when line is none.
func boxCells(line string) []string {
	parts := strings.Split(oneBar.Replace(strings.TrimSpace(line)), "│")
	if len(parts) < 3 || parts[0] != "" || parts[len(parts)-1] != "" {
		return nil
	}
	cells := parts[1 : len(parts)-1]
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	return cells
}

// joinRows joins the lines of a row, cell by cell: with a space, but
// between Chinese characters, which wrap without one.
func joinRows(lines [][]string) []string {
	row := append([]string(nil), lines[0]...)
	for _, l := range lines[1:] {
		for i, s := range l {
			if s == "" {
				continue
			}
			if row[i] != "" {
				last, _ := utf8.DecodeLastRuneInString(row[i])
				first, _ := utf8.DecodeRuneInString(s)
				if !wide(last) || !wide(first) {
					row[i] += " "
				}
			}
			row[i] += s
		}
	}
	return row
}

// wide reports whether r is a character of Chinese or Japanese, or their
// punctuation.
func wide(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana) || r >= 0x3000 && r <= 0x303F || r >= 0xFF00 && r <= 0xFFEF
}
