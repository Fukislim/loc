package main

import (
	"slices"
	"strings"
	"testing"
)

func refCountBranches(line string, keywords []string) int {
	n := 0
	for _, keyword := range keywords {
		if !wordBytes[keyword[len(keyword)-1]] {
			n += strings.Count(line, keyword)
			continue
		}
		for from := 0; ; {
			at := strings.Index(line[from:], keyword)
			if at < 0 {
				break
			}
			start, end := from+at, from+at+len(keyword)
			if (start == 0 || !wordBytes[line[start-1]]) && (end == len(line) || !wordBytes[line[end]]) {
				n++
			}
			from = end
		}
	}
	return n
}

func TestCountBranches(t *testing.T) {
	tests := []struct {
		name string
		file string
		line string
		want int
	}{
		{"go if with condition", "a.go", "if err != nil && retry {", 2},
		{"keyword inside identifier", "a.go", "diff := lifetime + forward + iffy", 0},
		{"for and or", "a.go", "for i := range n { if a || b {", 3},
		{"switch case", "a.go", "case \"x\", \"y\":", 1},
		{"python elif and", "a.py", "elif x and not y:", 2},
		{"python identifiers", "a.py", "candidate = order_for(android)", 0},
		{"rust match arm", "a.rs", "Some(x) => x,", 1},
		{"ruby unless", "a.rb", "return unless valid?", 1},
		{"shell", "a.sh", "if [ -f x ] && [ -d y ]; then", 2},
		{"powershell operator", "a.ps1", "if ($a -and $b) {", 2},
		{"keyword at line edges", "a.go", "if", 1},
		{"css has none", "a.css", "a:hover { color: red }", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lang, _ := detect(tt.file)
			if got := lang.matcher.count([]byte(tt.line)); got != tt.want {
				t.Errorf("matcher.count(%q) = %d, want %d", tt.line, got, tt.want)
			}
		})
	}
}

func TestBranchMatcherMatchesReference(t *testing.T) {
	lines := []string{
		"",
		"if",
		"if-and",
		"-if",
		"--and",
		"($a -and $b) -or ($c -and -if)",
		"a@if (@if) @else @for @each @while @@if",
		"a&&&b ||| ==> =>=> &&||",
		"if (x && y || z) { for (i = 0; i < n; i++) { switch (k) { case 1: catch(e) } } }",
		"WHEN when WHEN_1 _when when2",
		"if_else diff foreach when guard elsif unless until rescue and or elif except match cond loop repeat receive with",
		"ifeq ifneq ifdef ifndef && ||",
		"Some(x) => if a && b || c => d",
	}
	for _, lang := range languages {
		for _, line := range lines {
			got := lang.matcher.count([]byte(line))
			want := refCountBranches(line, lang.branches)
			if got != want {
				t.Errorf("%s on %q: matcher.count = %d, ref = %d", lang.name, line, got, want)
			}
		}
	}
}

func TestComplexityCountsCodeLinesOnly(t *testing.T) {
	lang, _ := detect("main.go")
	source := "// if this, for that\n/* while\n case */\nif ok {\n\tfor {\n\t}\n}\n"
	if got := countSourceWith([]byte(source), &lang, true).complexity; got != 2 {
		t.Errorf("complexity = %d, want 2 (comments must not count)", got)
	}
}

func TestProgrammingLanguagesHaveBranchKeywords(t *testing.T) {
	without := []string{"CSS", "Less", "Protobuf", "HCL", "TeX", "GraphQL", "TOML", "YAML", "Dockerfile", "Just", "HTML", "XML", "Markdown", "JSON"}
	for _, lang := range languages {
		if len(lang.branches) == 0 && !slices.Contains(without, lang.name) {
			t.Errorf("%s has no branch keywords, so its complexity is always 0", lang.name)
		}
	}
}
