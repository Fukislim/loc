package main

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"
)

type patternsFlag struct {
	patterns *[]string
}

func (f patternsFlag) String() string {
	if f.patterns == nil {
		return ""
	}
	return strings.Join(*f.patterns, ",")
}

func (f patternsFlag) Set(text string) error {
	for pattern := range strings.SplitSeq(text, ",") {
		pattern = cleanPattern(pattern)
		if pattern == "" {
			continue
		}
		if _, err := path.Match(pattern, ""); err != nil {
			return fmt.Errorf("bad pattern %q", pattern)
		}
		*f.patterns = append(*f.patterns, pattern)
	}
	return nil
}

func cleanPattern(pattern string) string {
	return strings.Trim(strings.TrimPrefix(strings.TrimSpace(filepath.ToSlash(pattern)), "./"), "/")
}

func isExcluded(file string, patterns []string) bool {
	parts := strings.Split(filepath.ToSlash(file), "/")
	for _, pattern := range patterns {
		if strings.Contains(pattern, "/") {
			for i := range parts {
				if ok, _ := path.Match(pattern, strings.Join(parts[:i+1], "/")); ok {
					return true
				}
			}
			continue
		}
		for _, part := range parts {
			if ok, _ := path.Match(pattern, part); ok {
				return true
			}
		}
	}
	return false
}

func withoutExcluded(paths, patterns []string) (kept []string, excluded int) {
	if len(patterns) == 0 {
		return paths, 0
	}
	for _, p := range paths {
		if !isExcluded(p, patterns) {
			kept = append(kept, p)
			continue
		}
		if _, ok := detect(p); ok {
			excluded++
		}
	}
	return kept, excluded
}
