package main

import "testing"

func TestFolderOf(t *testing.T) {
	tests := []struct {
		path  string
		depth int
		want  string
	}{
		{"main.go", 1, "./"},
		{"main.go", 3, "./"},
		{"crates/core/src/lib.rs", 1, "crates/"},
		{"crates/core/src/lib.rs", 2, "crates/core/"},
		{"crates/core/src/lib.rs", 9, "crates/core/src/"},
		{"lib/util.go", 2, "lib/"},
	}
	for _, tt := range tests {
		if got := folderOf(tt.path, tt.depth); got != tt.want {
			t.Errorf("folderOf(%q, %d) = %q, want %q", tt.path, tt.depth, got, tt.want)
		}
	}
}
