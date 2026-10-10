package main

import (
	"cmp"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type tuiView int

const (
	languagesView tuiView = iota
	foldersView
	filesView
)

var viewNames = []string{"Languages", "Folders", "Files"}

var tuiSortKeys = []string{"code", "lines", "complexity", "name"}

type tuiRow struct {
	name      string
	language  string
	folder    bool
	stats     stats
	languages map[string]int
}

type loadedMsg struct {
	dir     string
	cleanup func()
	files   []fileCount
	err     error
}

type tuiModel struct {
	target  string
	opts    options
	dir     string
	cleanup func()
	files   []fileCount
	loading bool
	err     error
	color   bool

	summary summary
	rows    []tuiRow

	view     tuiView
	sortKey  string
	folder   string
	language string
	filter   string
	cursor   [3]int
	offset   [3]int

	input     string
	inputMode rune
	help      bool

	width, height int
}

func newTUIModel(target string, opts options, color bool) tuiModel {
	return tuiModel{target: target, opts: opts, color: color, loading: true, sortKey: "code", width: 100, height: 30, cleanup: func() {}}
}

func runTUI(target string, opts options, stdout io.Writer) error {
	if !isTerminal(stdout) {
		return errors.New("--tui needs a terminal")
	}
	program := tea.NewProgram(newTUIModel(target, opts, os.Getenv("NO_COLOR") == ""), tea.WithAltScreen())
	final, err := program.Run()
	if m, ok := final.(tuiModel); ok {
		m.cleanup()
		if err == nil {
			err = m.err
		}
	}
	return err
}

func (m tuiModel) Init() tea.Cmd {
	return m.load()
}

func (m tuiModel) load() tea.Cmd {
	target, dir, all := m.target, m.dir, m.opts.all
	return func() tea.Msg {
		cleanup := func() {}
		if dir == "" {
			var err error
			if dir, cleanup, err = resolve(target); err != nil {
				return loadedMsg{cleanup: cleanup, err: err}
			}
		}
		files, _, err := collect(dir, all, nil)
		return loadedMsg{dir: dir, cleanup: cleanup, files: files, err: err}
	}
}

func (m tuiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case loadedMsg:
		m.loading = false
		if m.dir == "" {
			m.dir, m.cleanup = msg.dir, msg.cleanup
		}
		if msg.err != nil {
			m.err = msg.err
			return m, tea.Quit
		}
		m.files = msg.files
		m.refresh()
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m *tuiModel) refresh() {
	var kept []fileCount
	excluded := 0
	for _, file := range m.files {
		if isExcluded(file.path, m.opts.exclude) {
			excluded++
		} else {
			kept = append(kept, file)
		}
	}
	m.summary = summarize(kept, m.opts)
	m.summary.skippedExcluded = excluded
	m.rows = m.buildRows()
	m.clampCursor()
}

func (m tuiModel) handleKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	if key.String() == "ctrl+c" {
		return m, tea.Quit
	}
	if m.inputMode != 0 {
		m = m.handleInput(key)
		m.refresh()
		return m, nil
	}
	if m.help {
		m.help = false
		if key.String() == "q" {
			return m, tea.Quit
		}
		return m, nil
	}
	switch key.String() {
	case "q":
		return m, tea.Quit
	case "?":
		m.help = true
	case "1", "2", "3":
		m.view = tuiView(key.String()[0] - '1')
	case "tab":
		m.view = (m.view + 1) % 3
	case "shift+tab":
		m.view = (m.view + 2) % 3
	case "up", "k":
		m.move(-1)
		return m, nil
	case "down", "j":
		m.move(1)
		return m, nil
	case "pgup":
		m.move(-m.pageSize())
		return m, nil
	case "pgdown", " ":
		m.move(m.pageSize())
		return m, nil
	case "home":
		m.move(-len(m.rows))
		return m, nil
	case "end":
		m.move(len(m.rows))
		return m, nil
	case "enter", "right", "l":
		m.open()
	case "backspace", "left", "h", "esc":
		m.back()
	case "s":
		m.sortKey = tuiSortKeys[(slices.Index(tuiSortKeys, m.sortKey)+1)%len(tuiSortKeys)]
	case "/":
		m.view, m.inputMode, m.input = filesView, '/', m.filter
	case "x":
		m.inputMode, m.input = 'x', strings.Join(m.opts.exclude, ",")
	case "g":
		m.opts.generated = !m.opts.generated
	case "d":
		m.opts.data = !m.opts.data
	case "a":
		m.opts.all = !m.opts.all
		m.loading = true
		return m, m.load()
	}
	m.refresh()
	return m, nil
}

func (m tuiModel) handleInput(key tea.KeyMsg) tuiModel {
	switch key.Type {
	case tea.KeyEsc:
		m.inputMode = 0
	case tea.KeyEnter:
		m.apply()
		m.inputMode = 0
	case tea.KeyBackspace:
		if runes := []rune(m.input); len(runes) > 0 {
			m.input = string(runes[:len(runes)-1])
		}
	case tea.KeyRunes, tea.KeySpace:
		m.input += string(key.Runes)
	}
	if m.inputMode == '/' {
		m.filter = m.input
	}
	return m
}

func (m *tuiModel) apply() {
	if m.inputMode != 'x' {
		return
	}
	var patterns []string
	if err := (patternsFlag{&patterns}).Set(m.input); err == nil {
		m.opts.exclude = patterns
	}
}

func (m *tuiModel) open() {
	if len(m.rows) == 0 {
		return
	}
	row := m.rows[m.cursor[m.view]]
	switch {
	case m.view == languagesView:
		m.language, m.filter, m.view = row.name, "", filesView
		m.cursor[filesView], m.offset[filesView] = 0, 0
	case m.view == foldersView && row.folder:
		m.folder = path.Join(m.folder, strings.TrimSuffix(row.name, "/"))
		m.cursor[foldersView], m.offset[foldersView] = 0, 0
	}
}

func (m *tuiModel) back() {
	switch {
	case m.view == foldersView && m.folder != "":
		left := path.Base(m.folder) + "/"
		m.folder = strings.TrimPrefix(path.Dir(m.folder), ".")
		m.rows = m.buildRows()
		m.cursor[foldersView] = max(0, slices.IndexFunc(m.rows, func(r tuiRow) bool { return r.name == left }))
	case m.view == filesView && (m.language != "" || m.filter != ""):
		m.language, m.filter = "", ""
	}
}

func (m *tuiModel) move(delta int) {
	m.cursor[m.view] += delta
	m.clampCursor()
}

func (m *tuiModel) clampCursor() {
	n := len(m.rows)
	v := m.view
	m.cursor[v] = max(0, min(m.cursor[v], n-1))
	page := m.pageSize()
	m.offset[v] = max(0, min(m.offset[v], m.cursor[v]), m.cursor[v]-page+1)
}

func (m tuiModel) pageSize() int {
	return max(1, m.height-tuiChromeLines)
}

func (m tuiModel) buildRows() []tuiRow {
	var rows []tuiRow
	switch m.view {
	case languagesView:
		for name, st := range m.summary.languages {
			rows = append(rows, tuiRow{name: name, language: name, stats: st})
		}
	case foldersView:
		rows = folderRows(m.summary.files, m.folder)
	case filesView:
		filter := strings.ToLower(m.filter)
		for _, f := range m.summary.files {
			if (m.language == "" || f.language == m.language) && strings.Contains(strings.ToLower(f.path), filter) {
				rows = append(rows, tuiRow{name: filepath.ToSlash(f.path), language: f.language, stats: f.stats})
			}
		}
	}
	key := sortKeys[m.sortKey]
	slices.SortFunc(rows, func(a, b tuiRow) int {
		if m.sortKey == "name" {
			return strings.Compare(a.name, b.name)
		}
		return cmp.Or(cmp.Compare(key(b.stats), key(a.stats)), strings.Compare(a.name, b.name))
	})
	return rows
}

func folderRows(files []fileCount, folder string) []tuiRow {
	prefix := ""
	if folder != "" {
		prefix = folder + "/"
	}
	children := map[string]*tuiRow{}
	var order []string
	for _, f := range files {
		rest, ok := strings.CutPrefix(filepath.ToSlash(f.path), prefix)
		if !ok {
			continue
		}
		name, _, isFolder := strings.Cut(rest, "/")
		if isFolder {
			name += "/"
		}
		row, seen := children[name]
		if !seen {
			row = &tuiRow{name: name, folder: isFolder, languages: map[string]int{}}
			if !isFolder {
				row.language = f.language
			}
			children[name] = row
			order = append(order, name)
		}
		row.stats.add(f.stats)
		row.languages[f.language] += f.code
	}
	rows := make([]tuiRow, 0, len(order))
	for _, name := range order {
		rows = append(rows, *children[name])
	}
	return rows
}
