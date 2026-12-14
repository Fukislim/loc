package main

import "testing"

func TestRemoteURL(t *testing.T) {
	tests := []struct {
		target string
		url    string
		branch string
		ok     bool
	}{
		{"junegunn/fzf", "https://github.com/junegunn/fzf.git", "", true},
		{"junegunn/fzf@devel", "https://github.com/junegunn/fzf.git", "devel", true},
		{"junegunn/fzf@feature/new-ui", "https://github.com/junegunn/fzf.git", "feature/new-ui", true},
		{"https://gitlab.com/a/b.git", "https://gitlab.com/a/b.git", "", true},
		{"https://gitlab.com/a/b.git@v1.2.0", "https://gitlab.com/a/b.git", "v1.2.0", true},
		{"https://user@gitlab.com/a/b.git", "https://user@gitlab.com/a/b.git", "", true},
		{"git@github.com:owner/repo.git", "git@github.com:owner/repo.git", "", true},
		{"git@github.com:owner/repo.git@dev", "git@github.com:owner/repo.git", "dev", true},
		{"gh:owner/repo.git", "gh:owner/repo.git", "", true},
		{"--upload-pack=evil:repo.git", "", "", false},
		{"-oProxyCommand=x:repo.git", "", "", false},
		{"junegunn/fzf@", "", "", false},
		{"missing", "", "", false},
		{"a/b/c", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.target, func(t *testing.T) {
			url, branch, ok := remoteURL(tt.target)
			if url != tt.url || branch != tt.branch || ok != tt.ok {
				t.Errorf("remoteURL(%q) = %q, %q, %v, want %q, %q, %v", tt.target, url, branch, ok, tt.url, tt.branch, tt.ok)
			}
		})
	}
}
