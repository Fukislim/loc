package main

import (
	"slices"
	"testing"
)

func TestIsExcluded(t *testing.T) {
	tests := []struct {
		path     string
		patterns []string
		want     bool
	}{
		{"evals/tb/run.py", []string{"evals"}, true},
		{"crates/evals/x.rs", []string{"evals"}, true},
		{"crates/core/src/lib.rs", []string{"evals"}, false},
		{"db/migrations/001.sql", []string{"*.sql"}, true},
		{"main.go", []string{"main.go"}, true},
		{"cmd/main.go", []string{"main.go"}, true},
		{"crates/app-tui/src/app.rs", []string{"crates/app-tui"}, true},
		{"other/crates/app-tui/app.rs", []string{"crates/app-tui"}, false},
		{"crates/a/tests/x.rs", []string{"crates/*/tests"}, true},
		{"crates/a/src/x.rs", []string{"crates/*/tests"}, false},
		{"web/app.js", []string{"api", "web"}, true},
		{"webapp/app.js", []string{"web"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			if got := isExcluded(tt.path, tt.patterns); got != tt.want {
				t.Errorf("isExcluded(%q, %q) = %v, want %v", tt.path, tt.patterns, got, tt.want)
			}
		})
	}
}

func TestPatternsFlag(t *testing.T) {
	var patterns []string
	f := patternsFlag{&patterns}
	for _, value := range []string{"evals, ./crates/app-tui/", "*.sql", ""} {
		if err := f.Set(value); err != nil {
			t.Fatal(err)
		}
	}
	if want := []string{"evals", "crates/app-tui", "*.sql"}; !slices.Equal(patterns, want) {
		t.Errorf("patterns = %q, want %q", patterns, want)
	}
	if err := f.Set("[oops"); err == nil {
		t.Error("expected an error for a malformed pattern")
	}
}
