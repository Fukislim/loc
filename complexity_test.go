package main

import (
	"slices"
	"testing"
)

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
			if got := countBranches(tt.line, lang.branches); got != tt.want {
				t.Errorf("countBranches(%q) = %d, want %d", tt.line, got, tt.want)
			}
		})
	}
}

func TestComplexityCountsCodeLinesOnly(t *testing.T) {
	lang, _ := detect("main.go")
	source := "// if this, for that\n/* while\n case */\nif ok {\n\tfor {\n\t}\n}\n"
	if got := countSource([]byte(source), lang).complexity; got != 2 {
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
