package main

import (
	"errors"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func file(path, language string, code, complexity int) fileCount {
	return fileCount{path: path, language: language, test: isTestFile(path), stats: stats{files: 1, lines: code + 2, code: code, blanks: 2, complexity: complexity}}
}

var tuiFiles = []fileCount{
	file("main.go", "Go", 40, 5),
	file("crates/core/lib.rs", "Rust", 300, 20),
	file("crates/core/agent.rs", "Rust", 200, 60),
	file("crates/cli/main.rs", "Rust", 100, 10),
	file("scripts/build.py", "Python", 50, 8),
	file("docs/guide.md", "Markdown", 80, 0),
	{path: "web/app.min.js", language: "JavaScript", generated: true, stats: stats{files: 1, lines: 1, code: 1}},
}

func loadedModel(t *testing.T) tuiModel {
	t.Helper()
	m := newTUIModel("demo", options{}, false)
	return update(t, update(t, m, tea.WindowSizeMsg{Width: 100, Height: 24}), loadedMsg{dir: "demo", files: tuiFiles})
}

func update(t *testing.T, m tuiModel, msg tea.Msg) tuiModel {
	t.Helper()
	next, _ := m.Update(msg)
	return next.(tuiModel)
}

func press(t *testing.T, m tuiModel, keys ...string) tuiModel {
	t.Helper()
	for _, key := range keys {
		var msg tea.KeyMsg
		switch key {
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		case "backspace":
			msg = tea.KeyMsg{Type: tea.KeyBackspace}
		case "down":
			msg = tea.KeyMsg{Type: tea.KeyDown}
		case "tab":
			msg = tea.KeyMsg{Type: tea.KeyTab}
		default:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
		}
		m = update(t, m, msg)
	}
	return m
}

func rowNames(m tuiModel) []string {
	var names []string
	for _, r := range m.rows {
		names = append(names, r.name)
	}
	return names
}

func TestTUILanguagesLeaveOutGeneratedAndDataByDefault(t *testing.T) {
	m := loadedModel(t)
	if got, want := rowNames(m), []string{"Rust", "Python", "Go"}; !slices.Equal(got, want) {
		t.Errorf("languages = %v, want %v", got, want)
	}
	m = press(t, m, "d", "g")
	if got, want := rowNames(m), []string{"Rust", "Markdown", "Python", "Go", "JavaScript"}; !slices.Equal(got, want) {
		t.Errorf("languages with d and g = %v, want %v", got, want)
	}
}

func TestTUIFolderNavigation(t *testing.T) {
	m := press(t, loadedModel(t), "2")
	if got, want := rowNames(m), []string{"crates/", "scripts/", "main.go"}; !slices.Equal(got, want) {
		t.Fatalf("root folder rows = %v, want %v", got, want)
	}
	m = press(t, m, "enter")
	if m.folder != "crates" || !slices.Equal(rowNames(m), []string{"core/", "cli/"}) {
		t.Fatalf("inside crates: folder %q rows %v", m.folder, rowNames(m))
	}
	m = press(t, m, "enter")
	if got, want := rowNames(m), []string{"lib.rs", "agent.rs"}; !slices.Equal(got, want) {
		t.Fatalf("inside crates/core rows = %v, want %v", got, want)
	}
	m = press(t, m, "backspace", "down", "backspace")
	if m.folder != "" || m.rows[m.cursor[foldersView]].name != "crates/" {
		t.Errorf("after going back up, folder %q cursor on %q, want root with crates/ selected", m.folder, m.rows[m.cursor[foldersView]].name)
	}
}

func TestTUISortCyclesThroughKeys(t *testing.T) {
	m := press(t, loadedModel(t), "3")
	var orders [][]string
	for range tuiSortKeys {
		orders = append(orders, rowNames(m))
		m = press(t, m, "s")
	}
	if m.sortKey != "code" {
		t.Errorf("sort key after a full cycle = %q, want code", m.sortKey)
	}
	if got := orders[2][0]; got != "crates/core/agent.rs" {
		t.Errorf("first file by complexity = %q, want crates/core/agent.rs", got)
	}
	if got := orders[3][0]; got != "crates/cli/main.rs" {
		t.Errorf("first file by name = %q, want crates/cli/main.rs", got)
	}
}

func TestTUILanguageOpensItsFilesAndClearsTextFilter(t *testing.T) {
	m := press(t, loadedModel(t), "/", "z", "z", "enter", "1", "enter")
	if m.view != filesView || m.language != "Rust" || m.filter != "" {
		t.Fatalf("view %d language %q filter %q, want files view for Rust without text filter", m.view, m.language, m.filter)
	}
	if len(m.rows) != 3 {
		t.Errorf("Rust files = %v, want 3", rowNames(m))
	}
	m = press(t, m, "esc")
	if m.language != "" || len(m.rows) != 5 {
		t.Errorf("esc should clear the language filter, got %q with %d files", m.language, len(m.rows))
	}
}

func TestTUIFilterNarrowsFilesWhileTyping(t *testing.T) {
	m := press(t, loadedModel(t), "/", "c", "o", "r", "e")
	if got, want := rowNames(m), []string{"crates/core/lib.rs", "crates/core/agent.rs"}; !slices.Equal(got, want) {
		t.Errorf("filtered files = %v, want %v", got, want)
	}
	m = press(t, m, "backspace", "backspace", "backspace", "backspace", "enter")
	if len(m.rows) != 5 || m.inputMode != 0 {
		t.Errorf("clearing the filter should show all 5 files, got %v", rowNames(m))
	}
}

func TestTUIExcludePatterns(t *testing.T) {
	m := press(t, loadedModel(t), "x", "c", "r", "a", "t", "e", "s", "enter")
	if !slices.Equal(m.opts.exclude, []string{"crates"}) || slices.Contains(rowNames(m), "Rust") {
		t.Fatalf("exclude %v, languages %v", m.opts.exclude, rowNames(m))
	}
	if m.summary.skippedExcluded != 3 {
		t.Errorf("excluded files = %d, want 3", m.summary.skippedExcluded)
	}
	m = press(t, m, "x", "backspace", "backspace", "esc")
	if !slices.Equal(m.opts.exclude, []string{"crates"}) {
		t.Errorf("esc should cancel the edit, exclude = %v", m.opts.exclude)
	}
}

func TestTUIBadExcludePatternStaysOpenWithAnError(t *testing.T) {
	m := press(t, loadedModel(t), "x", "[", "enter")
	if m.inputMode != 'x' || !strings.Contains(ansi.Strip(m.View()), `bad pattern "["`) {
		t.Fatalf("a bad pattern should keep the input open and say why:\n%s", ansi.Strip(m.View()))
	}
	m = press(t, m, "backspace", "e", "v", "a", "l", "s", "enter")
	if m.inputMode != 0 || !slices.Equal(m.opts.exclude, []string{"evals"}) || strings.Contains(m.View(), "bad pattern") {
		t.Errorf("a fixed pattern should apply and clear the error, exclude = %v", m.opts.exclude)
	}
}

func TestTUIQuitAndHelp(t *testing.T) {
	m := press(t, loadedModel(t), "?")
	if !m.help || !strings.Contains(ansi.Strip(m.View()), "Shape the count") {
		t.Fatal("? should show the help")
	}
	if _, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")}); cmd == nil {
		t.Error("q in the help should quit")
	}
	m = press(t, m, "j")
	if m.help {
		t.Error("any other key should close the help")
	}
}

func TestTUILoadErrorQuits(t *testing.T) {
	m := newTUIModel("missing", options{}, false)
	next, cmd := m.Update(loadedMsg{err: errors.New("missing: no such file or directory")})
	if next.(tuiModel).err == nil || cmd == nil {
		t.Error("a load error should be kept and quit the program")
	}
}

func TestTUIHelpFitsAStandardTerminal(t *testing.T) {
	m := press(t, update(t, loadedModel(t), tea.WindowSizeMsg{Width: 80, Height: 24}), "?")
	if !strings.Contains(m.View(), "Press any key to close this help") {
		t.Errorf("the help is cut off in an 80x24 terminal:\n%s", ansi.Strip(m.View()))
	}
}

func TestTUIViewFitsTheWindow(t *testing.T) {
	for _, size := range [][2]int{{100, 24}, {60, 15}, {160, 50}} {
		m := update(t, loadedModel(t), tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for _, view := range []string{"1", "2", "3", "?"} {
			lines := strings.Split(press(t, m, view).View(), "\n")
			if len(lines) > size[1] {
				t.Errorf("%dx%d view %s has %d lines", size[0], size[1], view, len(lines))
			}
			for _, line := range lines {
				if w := ansi.StringWidth(line); w > size[0] {
					t.Errorf("%dx%d view %s line is %d wide: %q", size[0], size[1], view, w, ansi.Strip(line))
				}
			}
		}
	}
}

func TestTUINarrowWindowKeepsTheMostUsefulColumns(t *testing.T) {
	m := press(t, update(t, loadedModel(t), tea.WindowSizeMsg{Width: 80, Height: 24}), "2")
	header := ansi.Strip(strings.Split(m.View(), "\n")[5])
	for _, want := range []string{"Name", "Share", "Code", "Complexity", "Languages"} {
		if !strings.Contains(header, want) {
			t.Errorf("80 columns wide, header %q is missing %s", header, want)
		}
	}
	if strings.Contains(header, "Blanks") {
		t.Errorf("Blanks should be the first column to go: %q", header)
	}
}

func TestTUISelectedRowKeepsLanguageColors(t *testing.T) {
	m := newTUIModel("demo", options{}, true)
	m = update(t, update(t, m, tea.WindowSizeMsg{Width: 120, Height: 24}), loadedMsg{dir: "demo", files: tuiFiles})
	m = press(t, m, "2")
	selected := ""
	for _, line := range strings.Split(m.View(), "\n") {
		if strings.Contains(ansi.Strip(line), "crates/") {
			selected = line
		}
	}
	if !strings.HasPrefix(selected, selectedRow) {
		t.Fatalf("selected row should start with the highlight background: %q", selected)
	}
	if !strings.Contains(selected, paint("Rust", "█")[:19]) {
		t.Errorf("selected row lost the Rust color of its language bar: %q", selected)
	}
	if strings.Count(selected, reset) != 1 || !strings.HasSuffix(selected, reset) {
		t.Errorf("a reset inside the row would end the highlight early: %q", selected)
	}
}

func TestTUIShortensWideNamesToFit(t *testing.T) {
	m := update(t, newTUIModel("demo", options{}, false), tea.WindowSizeMsg{Width: 100, Height: 24})
	m = press(t, update(t, m, loadedMsg{dir: "demo", files: []fileCount{file("文档文档文档文档文档文档文档文档.go", "Go", 10, 1)}}), "3")
	for _, line := range strings.Split(m.View(), "\n") {
		if w := ansi.StringWidth(line); w > 100 {
			t.Errorf("line is %d wide: %q", w, ansi.Strip(line))
		}
	}
	if !strings.Contains(m.View(), "档文档.go") {
		t.Errorf("the wide name should be shortened from the left:\n%s", ansi.Strip(m.View()))
	}
}

func TestTUIIgnoresAllToggleWhileCounting(t *testing.T) {
	m := newTUIModel("demo", options{}, false)
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	if next.(tuiModel).opts.all || cmd != nil {
		t.Error("pressing a while counting should not start a second count")
	}
}

func testModel(t *testing.T, width int) tuiModel {
	t.Helper()
	files := []fileCount{file("main.go", "Go", 40, 5), file("main_test.go", "Go", 30, 3)}
	m := newTUIModel("demo", options{}, false)
	return update(t, update(t, m, tea.WindowSizeMsg{Width: width, Height: 24}), loadedMsg{dir: "demo", files: files})
}

func TestTUITitleSplitsCodeAndTestsLikeTheTable(t *testing.T) {
	title := ansi.Strip(strings.Split(testModel(t, 120).View(), "\n")[0])
	if !strings.Contains(title, "40 code · 30 tests") {
		t.Errorf("title %q should show code outside tests and tests apart, like the table", title)
	}
}

func TestTUICodeIncludesTestsWhenTheTestsColumnIsHidden(t *testing.T) {
	for _, tc := range []struct {
		width int
		want  []string
	}{
		{160, []string{"main_test.go", "Go", "42.9%", "32", "0", "0", "2", "30", "(100%)", "3"}},
		{50, []string{"main_test.go", "42.9%", "30", "3"}},
	} {
		lines := strings.Split(ansi.Strip(press(t, testModel(t, tc.width), "3").View()), "\n")
		for _, line := range lines {
			if fields := strings.Fields(line); slices.Contains(fields, "main_test.go") && !slices.Equal(fields[1:], tc.want) {
				t.Errorf("%d wide, header %q\nrow %q, want %q", tc.width, lines[5], fields[1:], tc.want)
			}
		}
	}
}

func TestTUIShowsGitignoreStatusAndWarning(t *testing.T) {
	m := newTUIModel("demo", options{}, true)
	m = update(t, update(t, m, tea.WindowSizeMsg{Width: 100, Height: 24}), loadedMsg{dir: "demo", files: tuiFiles, ignore: ignoreGitNoFile})
	view := m.View()
	if !strings.Contains(view, "\x1b[48;2;185;45;45;38;2;255;255;255;1m") || !strings.Contains(ansi.Strip(view), ".gitignore not found") {
		t.Errorf("expected red warning in TUI notes:\n%s", ansi.Strip(view))
	}
	for _, line := range strings.Split(view, "\n") {
		if w := ansi.StringWidth(line); w > 100 {
			t.Errorf("line is %d wide: %q", w, ansi.Strip(line))
		}
	}

	m = update(t, m, loadedMsg{dir: "demo", files: tuiFiles, ignore: ignoreGit})
	if !strings.Contains(ansi.Strip(m.View()), "Ignore  .gitignore found") {
		t.Errorf("expected .gitignore found in TUI notes:\n%s", ansi.Strip(m.View()))
	}
}
