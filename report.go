package main

import (
	"cmp"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	shareWidth   = len("100.0%")
	miniBarWidth = 10
)

type layout struct {
	color     bool
	marker    int
	nameWidth int
	numWidth  int
	widths    []int
	totalCode int
}

func newLayout(s summary, color bool) layout {
	l := layout{
		color:     color,
		nameWidth: len("Language"),
		numWidth:  numberWidth(s.total),
		totalCode: s.total.code,
	}
	if color {
		l.marker = utf8.RuneCountInString("● ")
	}
	testsWidth := max(l.numWidth, len(testsCell(s.total)))
	for name, language := range s.languages {
		l.nameWidth = max(l.nameWidth, len(name))
		testsWidth = max(testsWidth, len(testsCell(language)))
	}
	for name, f := range s.folders {
		l.nameWidth = max(l.nameWidth, len(name))
		testsWidth = max(testsWidth, len(testsCell(f.stats)))
	}
	l.widths = []int{l.numWidth, l.numWidth, l.numWidth, l.numWidth, l.numWidth, testsWidth}
	return l
}

func numberWidth(total stats) int {
	return max(len("Comments"), len(group(total.lines)))
}

func (l layout) width() int {
	width := l.marker + l.nameWidth + 2 + shareWidth
	for _, w := range l.widths {
		width += w + 2
	}
	return width
}

func render(w io.Writer, s summary, color bool) error {
	l := newLayout(s, color)
	var b strings.Builder
	if color && s.total.code > 0 {
		b.WriteString(languageBar(s, l.width()) + "\n\n")
	}
	l.writeLanguages(&b, s)
	if s.folders != nil {
		b.WriteString("\n")
		l.writeFolders(&b, s)
	}
	if len(s.largest) > 0 {
		b.WriteString("\n")
		l.writeLargest(&b, s.largest)
	}
	l.writeNotes(&b, s)
	_, err := io.WriteString(w, b.String())
	return err
}

func (l layout) writeLanguages(b *strings.Builder, s summary) {
	rule := strings.Repeat("─", l.width()) + "\n"
	l.writeRow(b, l.indent(), "Language", "Share", []string{"Files", "Lines", "Code", "Comments", "Blanks", "Tests"}, "")
	b.WriteString(rule)
	for _, name := range s.languageNames() {
		l.writeStats(b, l.dot(name), name, s.languages[name], "")
	}
	b.WriteString(rule)
	l.writeStats(b, l.indent(), "Total", s.total, "")
}

func (l layout) writeFolders(b *strings.Builder, s summary) {
	names := s.folderNames()
	mixes := make([]string, len(names))
	mixWidth := len("Languages")
	for i, name := range names {
		var visible int
		mixes[i], visible = languageMix(s.folders[name], l.color)
		mixWidth = max(mixWidth, visible)
	}
	rule := strings.Repeat("─", l.width()+2+mixWidth) + "\n"
	l.writeRow(b, l.indent(), "Folder", "Share", []string{"Files", "Lines", "Code", "Comments", "Blanks", "Tests"}, "Languages")
	b.WriteString(rule)
	for i, name := range names {
		l.writeStats(b, l.indent(), name, s.folders[name].stats, mixes[i])
	}
	b.WriteString(rule)
}

func (l layout) writeLargest(b *strings.Builder, files []fileCount) {
	pathWidth, languageWidth := len("File"), len("Language")
	for _, file := range files {
		pathWidth = max(pathWidth, len(filepath.ToSlash(file.path)))
		languageWidth = max(languageWidth, len(file.language))
	}
	widths := []int{l.numWidth, l.numWidth, l.numWidth, l.numWidth, len("Complexity")}
	ruleWidth := l.marker + pathWidth + 2 + languageWidth
	for _, w := range widths {
		ruleWidth += w + 2
	}
	rule := strings.Repeat("─", ruleWidth) + "\n"
	row := func(prefix, path, language string, numbers ...string) {
		fmt.Fprintf(b, "%s%-*s  %-*s", prefix, pathWidth, path, languageWidth, language)
		for i, n := range numbers {
			fmt.Fprintf(b, "  %*s", widths[i], n)
		}
		b.WriteString("\n")
	}
	row(l.indent(), "File", "Language", "Lines", "Code", "Comments", "Blanks", "Complexity")
	b.WriteString(rule)
	for _, f := range files {
		row(l.dot(f.language), filepath.ToSlash(f.path), f.language, group(f.lines), group(f.code), group(f.comments), group(f.blanks), group(f.complexity))
	}
	b.WriteString(rule)
}

func languageMix(f folder, color bool) (text string, visible int) {
	names := f.languageNames()
	main := names[0]
	text = main + " " + percent(f.languages[main], f.code)
	if len(names) > 1 {
		text += fmt.Sprintf(" +%d", len(names)-1)
	}
	if !color {
		return text, len(text)
	}
	return miniBar(names, f.languages) + " " + text, miniBarWidth + 1 + len(text)
}

func (l layout) writeStats(b *strings.Builder, prefix, name string, s stats, extra string) {
	numbers := []string{group(s.files), group(s.lines), group(s.nonTestCode()), group(s.comments), group(s.blanks), testsCell(s)}
	l.writeRow(b, prefix, name, percent(s.code, l.totalCode), numbers, extra)
}

func (l layout) writeRow(b *strings.Builder, prefix, name, share string, numbers []string, extra string) {
	fmt.Fprintf(b, "%s%-*s  %*s", prefix, l.nameWidth, name, shareWidth, share)
	for i, n := range numbers {
		fmt.Fprintf(b, "  %*s", l.widths[i], n)
	}
	if extra != "" {
		b.WriteString("  " + extra)
	}
	b.WriteString("\n")
}

func (l layout) dot(language string) string {
	if !l.color {
		return ""
	}
	return paint(language, "●") + " "
}

func (l layout) indent() string {
	return strings.Repeat(" ", l.marker)
}

const helpNote = "loc -h for more info and all flags"

func (m ignoreMode) warning() bool {
	return m == ignoreGitNoFile || m == ignoreWalk
}

func (m ignoreMode) note() string {
	switch m {
	case ignoreGit:
		return ".gitignore found"
	case ignoreGitNoFile:
		return ".gitignore not found — only node_modules and (.)venv skipped"
	case ignoreWalk:
		return "not a git repo — only hidden, node_modules and (.)venv skipped"
	case ignoreAll:
		return "off (-a, counting all files)"
	}
	return ""
}

func (l layout) writeNotes(b *strings.Builder, s summary) {
	b.WriteString("\n")
	bar := l.color && s.ignore.warning()
	if bar {
		b.WriteString(paintWarningBar(" "+s.ignore.note(), l.width()) + "\n")
	}
	for _, note := range append(notes(s, bar), [2]string{"Help", helpNote}) {
		fmt.Fprintf(b, "%-8s %s\n", note[0], note[1])
	}
}

func notes(s summary, skipIgnore bool) [][2]string {
	var list [][2]string
	if note := s.ignore.note(); note != "" && !skipIgnore {
		list = append(list, [2]string{"Ignore", note})
	}
	var skipped []string
	if s.skippedGenerated > 0 {
		skipped = append(skipped, quantity(s.skippedGenerated, "generated file")+" (-g)")
	}
	if s.skippedExcluded > 0 {
		skipped = append(skipped, quantity(s.skippedExcluded, "excluded file")+" (-x)")
	}
	if s.skippedData > 0 {
		skipped = append(skipped, quantity(s.skippedData, "data and docs file")+" (-d)")
	}
	if len(skipped) > 0 {
		list = append(list, [2]string{"Skipped", strings.Join(skipped, " · ")})
	}
	return list
}

// testsCell shows the code lines in test files and their part of all of s's code
// (tests included), as "1,276 (39%)".
func testsCell(s stats) string {
	if s.tests == 0 {
		return "0"
	}
	return fmt.Sprintf("%s (%.0f%%)", group(s.tests), math.Round(float64(s.tests)*100/float64(s.code)))
}

func quantity(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return group(n) + " " + noun + "s"
}

func languageBar(s summary, width int) string {
	codes := map[string]int{}
	for name, language := range s.languages {
		codes[name] = language.code
	}
	return stackedBar(s.languageNames(), codes, width)
}

func miniBar(names []string, codes map[string]int) string {
	bar := stackedBar(names, codes, miniBarWidth)
	if bar == "" {
		return strings.Repeat(" ", miniBarWidth)
	}
	return bar
}

func stackedBar(names []string, codes map[string]int, width int) string {
	amounts := make([]int, len(names))
	for i, name := range names {
		amounts[i] = codes[name]
	}
	var b strings.Builder
	for i, cells := range barCells(amounts, width) {
		if cells > 0 {
			b.WriteString(paint(names[i], strings.Repeat("█", cells)))
		}
	}
	return b.String()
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
	return strconv.FormatFloat(share(part, total), 'f', 1, 64) + "%"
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
