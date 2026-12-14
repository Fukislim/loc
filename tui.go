package main

import (
	"cmp"
	"errors"
	"io"
	"maps"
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
	name     string
	language string
	isFolder bool
	folder
}

type loadedMsg struct {
	dir     string
	cleanup func()
	files   []fileCount
	ignore  ignoreMode
	err     error
}

type tuiModel struct {
	target  string
	opts    options
	dir     string
	cleanup func()
	files   []fileCount
	ignore  ignoreMode
	loading bool
	err     error
	color   bool

	summary      summary
	rows         []tuiRow
	maxNameWidth int
	maxLangWidth int

	view     tuiView
	sortKey  string
	folder   string
	language string
	filter   string
	cursor   [3]int
	offset   [3]int

	input     string
	inputMode rune
	inputErr  error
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
			if dir, cleanup, err = resolve(target, io.Discard); err != nil {
				return loadedMsg{cleanup: cleanup, err: err}
			}
		}
		files, mode, err := collect(dir, all, nil)
		return loadedMsg{dir: dir, cleanup: cleanup, files: files, ignore: mode, err: err}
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
		m.ignore = msg.ignore
		m.recount()
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m *tuiModel) recount() {
	m.summary = summarize(m.files, m.opts)
	m.summary.ignore = m.ignore
	m.refresh()
}

func (m *tuiModel) setRows(rows []tuiRow) {
	m.rows = rows
	m.maxNameWidth, m.maxLangWidth = 0, len("Language")
	for _, r := range rows {
		m.maxNameWidth = max(m.maxNameWidth, len(r.name))
		m.maxLangWidth = max(m.maxLangWidth, len(r.language))
	}
}

func (m *tuiModel) refresh() {
	m.setRows(m.buildRows())
	m.clampCursor()
}

func (m tuiModel) handleKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.String() == "ctrl+c", m.help && key.String() == "q":
		return m, tea.Quit
	case m.inputMode != 0:
		m.handleInput(key)
		return m, nil
	case m.help:
		m.help = false
		return m, nil
	}
	if delta, ok := m.moveDelta(key.String()); ok {
		m.move(delta)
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
	case "enter", "right", "l":
		m.open()
	case "backspace", "left", "h", "esc":
		m.back()
		return m, nil
	case "s":
		m.sortKey = tuiSortKeys[(slices.Index(tuiSortKeys, m.sortKey)+1)%len(tuiSortKeys)]
	case "/":
		m.view, m.inputMode = filesView, '/'
	case "x":
		m.inputMode, m.input = 'x', strings.Join(m.opts.exclude, ",")
	case "g":
		m.opts.generated = !m.opts.generated
		m.recount()
		return m, nil
	case "d":
		m.opts.data = !m.opts.data
		m.recount()
		return m, nil
	case "a":
		if m.loading {
			return m, nil
		}
		m.opts.all = !m.opts.all
		m.loading = true
		return m, m.load()
	}
	m.refresh()
	return m, nil
}

func (m tuiModel) moveDelta(key string) (int, bool) {
	switch key {
	case "up", "k":
		return -1, true
	case "down", "j":
		return 1, true
	case "pgup":
		return -m.pageSize(), true
	case "pgdown", " ":
		return m.pageSize(), true
	case "home":
		return -len(m.rows), true
	case "end":
		return len(m.rows), true
	}
	return 0, false
}

func (m *tuiModel) handleInput(key tea.KeyMsg) {
	text := &m.input
	if m.inputMode == '/' {
		text = &m.filter
	}
	m.inputErr = nil
	switch key.Type {
	case tea.KeyEsc:
		m.inputMode = 0
	case tea.KeyEnter:
		if m.inputMode == 'x' {
			var patterns []string
			if m.inputErr = (patternsFlag{&patterns}).Set(m.input); m.inputErr != nil {
				return
			}
			m.opts.exclude = patterns
			m.recount()
		}
		m.inputMode = 0
	case tea.KeyBackspace:
		if runes := []rune(*text); len(runes) > 0 {
			*text = string(runes[:len(runes)-1])
		}
	case tea.KeyRunes, tea.KeySpace:
		*text += string(key.Runes)
	}
	if m.inputMode == '/' {
		m.refresh()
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
	case m.view == foldersView && row.isFolder:
		m.folder = path.Join(m.folder, strings.TrimSuffix(row.name, "/"))
		m.cursor[foldersView], m.offset[foldersView] = 0, 0
	}
}

func (m *tuiModel) back() {
	switch {
	case m.view == foldersView && m.folder != "":
		left := path.Base(m.folder) + "/"
		m.folder = strings.TrimPrefix(path.Dir(m.folder), ".")
		m.setRows(m.buildRows())
		m.cursor[foldersView] = max(0, slices.IndexFunc(m.rows, func(r tuiRow) bool { return r.name == left }))
		m.clampCursor()
	case m.view == filesView:
		m.language, m.filter = "", ""
		m.refresh()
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
		rows = make([]tuiRow, 0, len(m.summary.languages))
		for name, st := range m.summary.languages {
			rows = append(rows, tuiRow{name: name, language: name, folder: folder{stats: st}})
		}
	case foldersView:
		rows = folderRows(m.summary.files, m.folder)
	case filesView:
		filter := strings.ToLower(m.filter)
		for _, f := range m.summary.files {
			if m.language != "" && f.language != m.language {
				continue
			}
			name := filepath.ToSlash(f.path)
			if filter == "" || strings.Contains(strings.ToLower(name), filter) {
				rows = append(rows, tuiRow{name: name, language: f.language, folder: folder{stats: f.stats}})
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
	children := map[string]tuiRow{}
	for _, f := range files {
		rest, ok := strings.CutPrefix(filepath.ToSlash(f.path), prefix)
		if !ok {
			continue
		}
		name, _, isFolder := strings.Cut(rest, "/")
		if isFolder {
			name += "/"
		}
		row := children[name]
		row.name, row.isFolder = name, isFolder
		if !isFolder {
			row.language = f.language
		}
		row.addFile(f)
		children[name] = row
	}
	return slices.Collect(maps.Values(children))
}
