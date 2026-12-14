package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestBarCells(t *testing.T) {
	tests := []struct {
		name    string
		amounts []int
		width   int
		want    []int
	}{
		{"exact split", []int{3, 1}, 8, []int{6, 2}},
		{"remainders go to largest fractions", []int{1, 1, 1}, 10, []int{4, 3, 3}},
		{"tiny share can round to zero", []int{1000, 1}, 10, []int{10, 0}},
		{"nothing to draw", []int{0, 0}, 10, []int{0, 0}},
		{"single language fills the bar", []int{7}, 5, []int{5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := barCells(tt.amounts, tt.width); !slices.Equal(got, tt.want) {
				t.Errorf("barCells(%v, %d) = %v, want %v", tt.amounts, tt.width, got, tt.want)
			}
		})
	}
}

func TestPercent(t *testing.T) {
	tests := []struct {
		part, total int
		want        string
	}{
		{3, 5, "60.0%"},
		{1, 3, "33.3%"},
		{5, 5, "100.0%"},
		{0, 0, "0.0%"},
		{1, 16, "6.3%"},
	}
	for _, tt := range tests {
		if got := percent(tt.part, tt.total); got != tt.want {
			t.Errorf("percent(%d, %d) = %q, want %q", tt.part, tt.total, got, tt.want)
		}
	}
}

func TestRenderWithColor(t *testing.T) {
	files := []fileCount{
		{path: "main.go", language: "Go", stats: stats{files: 1, lines: 4, code: 2, comments: 1, blanks: 1}},
		{path: "lib/util.go", language: "Go", stats: stats{files: 1, lines: 1, code: 1}},
		{path: "README.md", language: "Markdown", stats: stats{files: 1, lines: 1, code: 1}},
		{path: "script.py", language: "Python", stats: stats{files: 1, lines: 2, code: 1, comments: 1}},
	}
	var b strings.Builder
	if err := render(&b, summarize(files, options{data: true}), true); err != nil {
		t.Fatal(err)
	}
	got := b.String()

	want := strings.Repeat("█", 78) + `

  Language   Share     Files     Lines      Code  Comments    Blanks     Tests
──────────────────────────────────────────────────────────────────────────────
● Go         60.0%         2         5         3         1         1         0
● Markdown   20.0%         1         1         1         0         0         0
● Python     20.0%         1         2         1         1         0         0
──────────────────────────────────────────────────────────────────────────────
  Total     100.0%         4         8         5         2         1         0

Help     loc -h for more info and all flags
`
	if plain := ansi.Strip(got); plain != want {
		t.Errorf("visible output mismatch\ngot:\n%s\nwant:\n%s", plain, want)
	}
	bar := strings.SplitN(got, "\n", 2)[0]
	wantBar := paint("Go", strings.Repeat("█", 47)) + paint("Markdown", strings.Repeat("█", 16)) + paint("Python", strings.Repeat("█", 15))
	if bar != wantBar {
		t.Errorf("bar segments = %q, want %q", bar, wantBar)
	}
}

func TestEveryLanguageHasAColor(t *testing.T) {
	for _, lang := range languages {
		if _, ok := colors[lang.name]; !ok {
			t.Errorf("no color for %q", lang.name)
		}
	}
}

func TestReadableColors(t *testing.T) {
	tests := []struct {
		language string
		want     string
	}{
		{"Go", "\x1b[38;2;0;173;216mx\x1b[39m"},
		{"Rust", "\x1b[38;2;222;165;132mx\x1b[39m"},
		{"JSON", "\x1b[38;2;102;102;102mx\x1b[39m"},
		{"Lua", "\x1b[38;2;96;96;176mx\x1b[39m"},
		{"Unknown", "\x1b[38;2;139;148;158mx\x1b[39m"},
	}
	for _, tt := range tests {
		t.Run(tt.language, func(t *testing.T) {
			if got := paint(tt.language, "x"); got != tt.want {
				t.Errorf("paint(%q) = %q, want %q", tt.language, got, tt.want)
			}
		})
	}
}

func TestEveryColorIsReadableOnDarkBackgrounds(t *testing.T) {
	for language, hex := range colors {
		r, g, b := readable(parseHex(hex))
		if lightness := (0.2126*float64(r) + 0.7152*float64(g) + 0.0722*float64(b)) / 255; lightness < minLightness-0.01 {
			t.Errorf("%s has lightness %.2f, want at least %.2f", language, lightness, minLightness)
		}
	}
}

func TestTestsCell(t *testing.T) {
	tests := []struct {
		s    stats
		want string
	}{
		{stats{code: 3270, tests: 1276}, "1,276 (39%)"},
		{stats{code: 10}, "0"},
		{stats{code: 4, tests: 4}, "4 (100%)"},
		{stats{code: 3, tests: 2}, "2 (67%)"},
	}
	for _, tt := range tests {
		if got := testsCell(tt.s); got != tt.want {
			t.Errorf("testsCell(%+v) = %q, want %q", tt.s, got, tt.want)
		}
	}
}

func TestRenderWarningBarWhenGitignoreMissing(t *testing.T) {
	files := []fileCount{
		{path: "main.go", language: "Go", stats: stats{files: 1, lines: 2, code: 2}},
	}
	s := summarize(files, options{})
	s.ignore = ignoreGitNoFile

	var colored strings.Builder
	if err := render(&colored, s, true); err != nil {
		t.Fatal(err)
	}
	got := colored.String()
	if !strings.Contains(got, "\x1b[48;2;185;45;45;38;2;255;255;255;1m") {
		t.Errorf("expected red warning bar escape sequence:\n%q", got)
	}
	if strings.Contains(ansi.Strip(got), "Ignore   ") {
		t.Errorf("colored warning bar should replace the plain Ignore row:\n%s", ansi.Strip(got))
	}
	if !strings.Contains(ansi.Strip(got), ".gitignore not found") {
		t.Errorf("expected missing .gitignore message:\n%s", ansi.Strip(got))
	}

	var plain strings.Builder
	if err := render(&plain, s, false); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plain.String(), "\x1b[") {
		t.Errorf("plain render should not emit ANSI codes:\n%q", plain.String())
	}
	if !strings.Contains(plain.String(), "Ignore   .gitignore not found") {
		t.Errorf("plain render should include Ignore note:\n%s", plain.String())
	}
}
