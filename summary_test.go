package main

import (
	"slices"
	"testing"
)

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

func TestSummarizeTopKMatchesFullSort(t *testing.T) {
	files := []fileCount{
		{path: "z.go", language: "Go", stats: stats{files: 1, lines: 20, code: 10, complexity: 5}},
		{path: "a.go", language: "Go", stats: stats{files: 1, lines: 20, code: 10, complexity: 5}},
		{path: "m.go", language: "Go", stats: stats{files: 1, lines: 40, code: 30, complexity: 2}},
		{path: "b.go", language: "Go", stats: stats{files: 1, lines: 15, code: 15, complexity: 5}},
		{path: "c.go", language: "Go", stats: stats{files: 1, lines: 100, code: 5, complexity: 9}},
		{path: "d.go", language: "Go", stats: stats{files: 1, lines: 50, code: 25, complexity: 5}},
		{path: "e.go", language: "Go", stats: stats{files: 1, lines: 5, code: 5, complexity: 0}},
	}
	for sortKey := range sortKeys {
		for _, limit := range []int{1, 2, 3, 5, 7, 20} {
			got := summarize(files, options{top: limit, sort: sortKey}).largest
			want := slices.Clone(files)
			key := sortKeys[sortKey]
			slices.SortFunc(want, func(a, b fileCount) int { return compareLargest(a, b, key) })
			want = want[:min(limit, len(want))]
			if !slices.Equal(got, want) {
				t.Errorf("sort=%s top=%d:\ngot:  %v\nwant: %v", sortKey, limit, got, want)
			}
		}
	}
}
