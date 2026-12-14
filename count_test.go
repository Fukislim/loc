package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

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
			if got := countSourceWith([]byte(tt.source), &lang, true); got != tt.want {
				t.Errorf("countSourceWith() = %+v, want %+v", got, tt.want)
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

func TestReadFileIntoHandlesLargeAndBinaryFiles(t *testing.T) {
	dir := t.TempDir()
	largeText := bytes.Repeat([]byte("package main\n"), 8000)
	largePath := filepath.Join(dir, "large.go")
	if err := os.WriteFile(largePath, largeText, 0o644); err != nil {
		t.Fatal(err)
	}
	binData := append(bytes.Repeat([]byte("a"), 7999), 0)
	binData = append(binData, bytes.Repeat([]byte("b"), 100000)...)
	binPath := filepath.Join(dir, "bin.go")
	if err := os.WriteFile(binPath, binData, 0o644); err != nil {
		t.Fatal(err)
	}
	lateNull := append(bytes.Repeat([]byte("a"), 8000), 0)
	latePath := filepath.Join(dir, "late.go")
	if err := os.WriteFile(latePath, lateNull, 0o644); err != nil {
		t.Fatal(err)
	}

	scratch := make([]byte, 0, initReadBuf)
	got, binary, err := readFileInto(largePath, int64(len(largeText)), scratch)
	if err != nil || binary || !bytes.Equal(got, largeText) {
		t.Fatalf("large text: err=%v binary=%v len=%d want=%d", err, binary, len(got), len(largeText))
	}
	_, binary, err = readFileInto(binPath, -1, got[:0])
	if err != nil || !binary {
		t.Fatalf("binary file: err=%v binary=%v, want binary=true", err, binary)
	}
	got, binary, err = readFileInto(latePath, -1, got[:0])
	if err != nil || binary || !bytes.Equal(got, lateNull) {
		t.Fatalf("null after 8000 bytes: err=%v binary=%v len=%d", err, binary, len(got))
	}
}
