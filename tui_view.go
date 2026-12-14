package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

const (
	tuiChromeLines = 11
	bold           = "\x1b[1m"
	dim            = "\x1b[2m"
	reverse        = "\x1b[7m"
	selectedRow    = "\x1b[48;2;55;58;64m"
	reset          = "\x1b[0m"
)

type column struct {
	header string
	width  int
	value  func(tuiRow) string
	left   bool
}

var dropOrder = []string{"Blanks", "Comments", "Lines", "Tests", "Files", "Languages", "Language", "Complexity"}

const minNameWidth = 16

func fitColumns(columns []column, width int) []column {
	for _, header := range dropOrder {
		used := minNameWidth + 4
		for _, c := range columns {
			used += c.width + 2
		}
		if used <= width {
			break
		}
		columns = slices.DeleteFunc(columns, func(c column) bool { return c.header == header })
	}
	return foldTestsIntoCode(columns)
}

func foldTestsIntoCode(columns []column) []column {
	if slices.ContainsFunc(columns, func(c column) bool { return c.header == "Tests" }) {
		return columns
	}
	for i, c := range columns {
		if c.header == "Code" {
			columns[i].value = func(r tuiRow) string { return group(r.stats.code) }
		}
	}
	return columns
}

func (m tuiModel) View() string {
	if m.err != nil {
		return ""
	}
	lines := []string{m.titleLine(), m.barLine(), "", m.tabsLine(), ""}
	if m.help {
		lines = append(lines, helpLines[:min(len(helpLines), m.pageSize()+3)]...)
	} else {
		lines = append(lines, m.tableLines()...)
	}
	for len(lines) < m.height-3 {
		lines = append(lines, "")
	}
	lines = append(lines, m.notesLine(), m.togglesLine(), m.footerLine())
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, m.width, "…")
	}
	return strings.Join(lines, "\n")
}

func (m tuiModel) titleLine() string {
	t := m.summary.total
	status := fmt.Sprintf("%s files · %s lines · %s code · %s tests", group(t.files), group(t.lines), group(t.nonTestCode()), group(t.tests))
	if m.loading {
		status = "counting…"
	}
	left := " " + bold + "loc" + reset + "  " + m.target
	return left + strings.Repeat(" ", max(2, m.width-ansi.StringWidth(left)-len(status)-1)) + dim + status + reset
}

func (m tuiModel) barLine() string {
	if !m.color || m.summary.total.code == 0 {
		return ""
	}
	return " " + languageBar(m.summary, max(1, m.width-2))
}

func (m tuiModel) tabsLine() string {
	var b strings.Builder
	b.WriteString(" ")
	for i, name := range viewNames {
		label := fmt.Sprintf(" %d %s ", i+1, name)
		if tuiView(i) == m.view {
			label = reverse + bold + label + reset
		}
		b.WriteString(label + " ")
	}
	if context := m.context(); context != "" {
		b.WriteString("  " + context)
	}
	right := "sort: " + m.sortKey
	return b.String() + strings.Repeat(" ", max(2, m.width-ansi.StringWidth(b.String())-len(right)-1)) + dim + right + reset
}

func (m tuiModel) context() string {
	switch m.view {
	case foldersView:
		return bold + "./" + m.folder + strings.Repeat("/", min(1, len(m.folder))) + reset
	case filesView:
		var parts []string
		if m.language != "" {
			parts = append(parts, m.dot(m.language)+m.language)
		}
		if m.filter != "" {
			parts = append(parts, fmt.Sprintf("matching %q", m.filter))
		}
		return strings.Join(parts, " · ")
	}
	return ""
}

func (m tuiModel) togglesLine() string {
	toggle := func(key, label string, on bool) string {
		state := dim + "off" + reset
		if on {
			state = bold + "on" + reset
		}
		return fmt.Sprintf("%s%s%s %s %s", bold, key, reset, label, state)
	}
	exclude := dim + "none" + reset
	if len(m.opts.exclude) > 0 {
		exclude = bold + strings.Join(m.opts.exclude, ",") + reset
	}
	return " " + strings.Join([]string{
		toggle("a", "ignored files", m.opts.all),
		toggle("g", "generated", m.opts.generated),
		toggle("d", "data & docs", m.opts.data),
		bold + "x" + reset + " exclude " + exclude,
	}, "   ")
}

func (m tuiModel) columns() []column {
	t := m.summary.total
	numWidth := numberWidth(t)
	number := func(header string, get func(stats) int) column {
		return column{header: header, width: max(numWidth, len(header)), value: func(r tuiRow) string { return group(get(r.stats)) }}
	}
	share := column{header: "Share", width: shareWidth, value: func(r tuiRow) string { return percent(r.stats.code, t.code) }}
	counts := []column{
		number("Lines", func(s stats) int { return s.lines }),
		number("Code", func(s stats) int { return s.nonTestCode() }),
		number("Comments", func(s stats) int { return s.comments }),
		number("Blanks", func(s stats) int { return s.blanks }),
		{header: "Tests", width: numWidth + len(" (100%)"), value: func(r tuiRow) string { return testsCell(r.stats) }},
		number("Complexity", func(s stats) int { return s.complexity }),
	}
	files := number("Files", func(s stats) int { return s.files })
	switch m.view {
	case filesView:
		language := column{header: "Language", width: len("Language"), value: func(r tuiRow) string { return r.language }, left: true}
		for _, r := range m.rows {
			language.width = max(language.width, len(r.language))
		}
		return append([]column{language, share}, counts...)
	case foldersView:
		mix := column{header: "Languages", width: miniBarWidth + len(" Python 100.0% +9"), value: m.mix, left: true}
		return append(append([]column{share, files}, counts...), mix)
	}
	return append([]column{share, files}, counts...)
}

func (c column) align(text string) string {
	gap := strings.Repeat(" ", max(0, c.width-ansi.StringWidth(text)))
	if c.left {
		return text + gap
	}
	return gap + text
}

func (m tuiModel) mix(r tuiRow) string {
	if !r.isFolder {
		return ""
	}
	text, _ := languageMix(r.folder, m.color)
	return text
}

func (m tuiModel) tableLines() []string {
	if m.loading && len(m.files) == 0 {
		action := "Counting"
		if _, _, remote := remoteURL(m.target); remote && m.dir == "" {
			action = "Cloning and counting"
		}
		return []string{"", "   " + action + " " + m.target + " …"}
	}
	columns := fitColumns(m.columns(), m.width)
	fixed := 0
	for _, c := range columns {
		fixed += c.width + 2
	}
	nameHeader := map[tuiView]string{languagesView: "Language", foldersView: "Name", filesView: "File"}[m.view]
	nameWidth := max(minNameWidth, m.width-fixed-4)
	if longest := m.longestName(); longest < nameWidth {
		nameWidth = max(len(nameHeader), longest)
	}

	header := "   " + pad(nameHeader, nameWidth)
	for _, c := range columns {
		header += "  " + c.align(c.header)
	}
	rule := " " + dim + strings.Repeat("─", max(1, m.width-2)) + reset
	lines := []string{bold + header + reset, rule}

	if len(m.rows) == 0 {
		lines = append(lines, "", "   "+dim+m.emptyMessage()+reset)
	}
	end := min(len(m.rows), m.offset[m.view]+m.pageSize())
	for i := m.offset[m.view]; i < end; i++ {
		lines = append(lines, m.rowLine(m.rows[i], columns, nameWidth, i == m.cursor[m.view]))
	}
	for len(lines) < m.pageSize()+2 {
		lines = append(lines, "")
	}
	return append(lines, rule)
}

func (m tuiModel) longestName() int {
	longest := 0
	for _, r := range m.rows {
		longest = max(longest, len(r.name))
	}
	return longest
}

func (m tuiModel) rowLine(r tuiRow, columns []column, nameWidth int, selected bool) string {
	marker := m.dot(r.language)
	if r.isFolder {
		marker = "▸ "
	}
	cells := pad(shorten(r.name, nameWidth), nameWidth)
	for _, c := range columns {
		cells += "  " + c.align(c.value(r))
	}
	line := " " + marker + cells
	switch {
	case selected && m.color:
		return selectedRow + pad(line, m.width) + reset
	case selected:
		return reverse + pad(line, m.width) + reset
	}
	return line
}

func (m tuiModel) dot(language string) string {
	if language == "" {
		return "  "
	}
	if !m.color {
		return "● "
	}
	return paint(language, "●") + " "
}

func (m tuiModel) emptyMessage() string {
	switch {
	case m.view == filesView && (m.language != "" || m.filter != ""):
		return "No files match. Press esc to clear the filter."
	case len(m.files) > 0:
		return "Nothing counted. Press g, d or x to change what is left out."
	}
	return "No source files found."
}

func (m tuiModel) notesLine() string {
	var parts []string
	bar := m.color && m.summary.ignore.warning()
	if bar {
		parts = append(parts, paintWarningBar(" "+m.summary.ignore.note()+" ", 0))
	}
	for _, note := range notes(m.summary, bar) {
		parts = append(parts, bold+note[0]+reset+"  "+note[1])
	}
	return " " + strings.Join(parts, "   │   ")
}

func (m tuiModel) footerLine() string {
	switch m.inputMode {
	case '/':
		return " " + bold + "filter files:" + reset + " " + m.filter + "█   " + dim + "enter keep · esc close" + reset
	case 'x':
		hint := dim + "names, globs or paths, comma-separated · enter apply · esc cancel" + reset
		if m.inputErr != nil {
			hint = bold + m.inputErr.Error() + reset
		}
		return " " + bold + "exclude:" + reset + " " + m.input + "█   " + hint
	}
	hints := []string{"? help", "q quit", "↑↓ move", "enter open", "⌫ back", "tab view", "s sort", "/ filter", "a g d x toggle"}
	return " " + dim + strings.Join(hints, "  ") + reset
}

var helpLines = []string{
	"   " + bold + "Views" + reset,
	"   1 2 3, tab     Languages, Folders, Files",
	"   ↑ ↓ j k        move          pgup pgdn space   page          home end   first, last",
	"   enter → l      Languages: show that language's files · Folders: open the folder",
	"   ⌫ ← h esc      Folders: up one level · Files: clear the language and text filter",
	"",
	"   " + bold + "Shape the count" + reset,
	"   s              sort by code, lines, complexity or name",
	"   /              filter files by path (case-insensitive)",
	"   a              also count files .gitignore excludes, and hidden ones (recounts)",
	"   g              also count generated files: lockfiles, minified, \"DO NOT EDIT\"",
	"   d              also count data and docs: JSON, YAML, TOML, XML, Markdown",
	"   x              exclude names, globs or paths, e.g. evals,*.sql,crates/*/tests",
	"",
	"   " + bold + "Columns" + reset + "        Code + Tests: all code · Share: part of it · Complexity: branch points (if, for, &&, …)",
	"   " + dim + "Press any key to close this help. q quits." + reset,
}

func pad(text string, width int) string {
	return text + strings.Repeat(" ", max(0, width-ansi.StringWidth(text)))
}

func shorten(name string, width int) string {
	if ansi.StringWidth(name) <= width {
		return name
	}
	return "…" + ansi.TruncateLeft(name, ansi.StringWidth(name)-width+1, "")
}
