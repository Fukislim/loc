package main

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func render(w io.Writer, byLanguage map[string]stats) error {
	names := slices.SortedFunc(maps.Keys(byLanguage), func(a, b string) int {
		return cmp.Or(cmp.Compare(byLanguage[b].code, byLanguage[a].code), strings.Compare(a, b))
	})
	var total stats
	nameWidth := len("Language")
	for _, name := range names {
		total.add(byLanguage[name])
		nameWidth = max(nameWidth, len(name))
	}
	numWidth := max(len("Comments"), len(group(total.lines)))
	rule := strings.Repeat("─", nameWidth+5*(numWidth+2))

	var b strings.Builder
	fmt.Fprintf(&b, "%-*s", nameWidth, "Language")
	for _, header := range []string{"Files", "Lines", "Code", "Comments", "Blanks"} {
		fmt.Fprintf(&b, "  %*s", numWidth, header)
	}
	fmt.Fprintf(&b, "\n%s\n", rule)
	for _, name := range names {
		writeRow(&b, name, byLanguage[name], nameWidth, numWidth)
	}
	fmt.Fprintf(&b, "%s\n", rule)
	writeRow(&b, "Total", total, nameWidth, numWidth)

	_, err := io.WriteString(w, b.String())
	return err
}

func writeRow(b *strings.Builder, name string, s stats, nameWidth, numWidth int) {
	fmt.Fprintf(b, "%-*s", nameWidth, name)
	for _, n := range []int{s.files, s.lines, s.code, s.comments, s.blanks} {
		fmt.Fprintf(b, "  %*s", numWidth, group(n))
	}
	b.WriteString("\n")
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
