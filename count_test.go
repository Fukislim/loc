package main

import "testing"

func TestCountSource(t *testing.T) {
	tests := []struct {
		name   string
		file   string
		source string
		want   stats
	}{
		{
			name:   "go line and block comments",
			file:   "main.go",
			source: "package main\n\n// doc\n/* one\n   two */\nfunc main() {}\n",
			want:   stats{files: 1, lines: 6, code: 2, comments: 3, blanks: 1},
		},
		{
			name:   "code after closing block comment",
			file:   "main.go",
			source: "/* start\nend */ x := 1\n",
			want:   stats{files: 1, lines: 2, code: 1, comments: 1},
		},
		{
			name:   "single line block comment",
			file:   "main.go",
			source: "/* note */\n/**/\n",
			want:   stats{files: 1, lines: 2, comments: 2},
		},
		{
			name:   "block start inside string stays code",
			file:   "routes.go",
			source: "r.Get(\"/api/*\", h)\nreturn\n",
			want:   stats{files: 1, lines: 2, code: 2},
		},
		{
			name:   "trailing comment counts as code",
			file:   "main.go",
			source: "x := 1 // set x\n",
			want:   stats{files: 1, lines: 1, code: 1},
		},
		{
			name:   "python hash comments and indentation",
			file:   "app.py",
			source: "#!/usr/bin/env python\n\ndef f():\n    # inner\n    return 1",
			want:   stats{files: 1, lines: 5, code: 2, comments: 2, blanks: 1},
		},
		{
			name:   "lua block comment wins over line comment",
			file:   "init.lua",
			source: "--[[ block\nstill comment ]]\n-- line\nprint(1)\n",
			want:   stats{files: 1, lines: 4, code: 1, comments: 3},
		},
		{
			name:   "html comments",
			file:   "index.html",
			source: "<!-- a\nb -->\n<p>hi</p>\n",
			want:   stats{files: 1, lines: 3, code: 1, comments: 2},
		},
		{
			name:   "json has no comments",
			file:   "data.json",
			source: "{\n  \"a\": \"// b\"\n}\n",
			want:   stats{files: 1, lines: 3, code: 3},
		},
		{
			name:   "crlf line endings",
			file:   "main.go",
			source: "// a\r\n\r\nx := 1\r\n",
			want:   stats{files: 1, lines: 3, code: 1, comments: 1, blanks: 1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lang, ok := detect(tt.file)
			if !ok {
				t.Fatalf("detect(%q) found no language", tt.file)
			}
			if got := countSource([]byte(tt.source), lang); got != tt.want {
				t.Errorf("countSource() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestDetect(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"cmd/main.go", "Go"},
		{"SCRIPT.PY", "Python"},
		{"build/Makefile", "Makefile"},
		{"rules.mk", "Makefile"},
		{"Dockerfile", "Dockerfile"},
		{"CMakeLists.txt", "CMake"},
		{"app.tsx", "TSX"},
		{"notes.txt", ""},
		{"LICENSE", ""},
		{"image.png", ""},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			lang, _ := detect(tt.path)
			if lang.name != tt.want {
				t.Errorf("detect(%q) = %q, want %q", tt.path, lang.name, tt.want)
			}
		})
	}
}

func TestGroup(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{0, "0"},
		{999, "999"},
		{1000, "1,000"},
		{1234567, "1,234,567"},
	}
	for _, tt := range tests {
		if got := group(tt.n); got != tt.want {
			t.Errorf("group(%d) = %q, want %q", tt.n, got, tt.want)
		}
	}
}

func TestRemoteURL(t *testing.T) {
	tests := []struct {
		target string
		want   string
		ok     bool
	}{
		{"junegunn/fzf", "https://github.com/junegunn/fzf.git", true},
		{"https://gitlab.com/a/b.git", "https://gitlab.com/a/b.git", true},
		{"gh:owner/repo.git", "gh:owner/repo.git", true},
		{"missing", "", false},
		{"a/b/c", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.target, func(t *testing.T) {
			got, ok := remoteURL(tt.target)
			if got != tt.want || ok != tt.ok {
				t.Errorf("remoteURL(%q) = %q, %v, want %q, %v", tt.target, got, ok, tt.want, tt.ok)
			}
		})
	}
}
