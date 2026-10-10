package main

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const shareWidth = len("100.0%")

type layout struct {
	marker    int
	nameWidth int
	numWidth  int
	totalCode int
}

func (l layout) width() int {
	return l.marker + l.nameWidth + 2 + shareWidth + 5*(l.numWidth+2)
}

func render(w io.Writer, s summary, color bool) error {
	byLanguage, total := s.languages, s.total
	names := slices.SortedFunc(maps.Keys(byLanguage), func(a, b string) int {
		return cmp.Or(cmp.Compare(byLanguage[b].code, byLanguage[a].code), strings.Compare(a, b))
	})
	l := layout{nameWidth: len("Language")}
	for _, name := range names {
		l.nameWidth = max(l.nameWidth, len(name))
	}
	l.numWidth = max(len("Comments"), len(group(total.lines)))
	l.totalCode = total.code
	if color {
		l.marker = utf8.RuneCountInString("● ")
	}
	rule := strings.Repeat("─", l.width()) + "\n"

	var b strings.Builder
	if color && total.code > 0 {
		writeBar(&b, names, byLanguage, l.width())
	}
	b.WriteString(strings.Repeat(" ", l.marker))
	fmt.Fprintf(&b, "%-*s  %*s", l.nameWidth, "Language", shareWidth, "Share")
	for _, header := range []string{"Files", "Lines", "Code", "Comments", "Blanks"} {
		fmt.Fprintf(&b, "  %*s", l.numWidth, header)
	}
	b.WriteString("\n" + rule)
	for _, name := range names {
		if color {
			b.WriteString(paint(name, "●") + " ")
		}
		l.writeRow(&b, name, byLanguage[name])
	}
	b.WriteString(rule + strings.Repeat(" ", l.marker))
	l.writeRow(&b, "Total", total)
	writeNotes(&b, s)

	_, err := io.WriteString(w, b.String())
	return err
}

func (l layout) writeRow(b *strings.Builder, name string, s stats) {
	fmt.Fprintf(b, "%-*s  %*s", l.nameWidth, name, shareWidth, percent(s.code, l.totalCode))
	for _, n := range []int{s.files, s.lines, s.code, s.comments, s.blanks} {
		fmt.Fprintf(b, "  %*s", l.numWidth, group(n))
	}
	b.WriteString("\n")
}

func writeNotes(b *strings.Builder, s summary) {
	var notes [][2]string
	if s.total.code > 0 {
		notes = append(notes, [2]string{"Tests", testsNote(s)})
	}
	var skipped []string
	if s.skippedGenerated > 0 {
		skipped = append(skipped, quantity(s.skippedGenerated, "generated file")+" (-g)")
	}
	if s.skippedData > 0 {
		skipped = append(skipped, quantity(s.skippedData, "data and docs file")+" (-d)")
	}
	if len(skipped) > 0 {
		notes = append(notes, [2]string{"Skipped", strings.Join(skipped, " · ")})
	}
	if len(notes) > 0 {
		b.WriteString("\n")
	}
	for _, note := range notes {
		fmt.Fprintf(b, "%-8s %s\n", note[0], note[1])
	}
}

func testsNote(s summary) string {
	if s.tests.files == 0 {
		return "none found"
	}
	return fmt.Sprintf("%s · %s of code · %s of all code",
		quantity(s.tests.files, "file"), quantity(s.tests.code, "line"), percent(s.tests.code, s.total.code))
}

func quantity(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return group(n) + " " + noun + "s"
}

func writeBar(b *strings.Builder, names []string, byLanguage map[string]stats, width int) {
	codes := make([]int, len(names))
	for i, name := range names {
		codes[i] = byLanguage[name].code
	}
	for i, cells := range barCells(codes, width) {
		if cells > 0 {
			b.WriteString(paint(names[i], strings.Repeat("█", cells)))
		}
	}
	b.WriteString("\n\n")
}

func barCells(amounts []int, width int) []int {
	total := 0
	for _, amount := range amounts {
		total += amount
	}
	cells := make([]int, len(amounts))
	if total == 0 {
		return cells
	}
	remainders := make([]int, len(amounts))
	left := width
	for i, amount := range amounts {
		cells[i] = amount * width / total
		remainders[i] = amount * width % total
		left -= cells[i]
	}
	order := make([]int, len(amounts))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(remainders[b], remainders[a]) })
	for _, i := range order[:left] {
		cells[i]++
	}
	return cells
}

func percent(part, total int) string {
	if total == 0 {
		return "0.0%"
	}
	return strconv.FormatFloat(float64(part)*100/float64(total), 'f', 1, 64) + "%"
}

func group(n int) string {
	digits := strconv.Itoa(n)
	var b strings.Builder
	for i, digit := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(digit)
	}
	return b.String()
}
