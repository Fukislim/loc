package main

import (
	"fmt"
	"path"
	"path/filepath"
	"slices"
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
	if len(patterns) == 0 {
		return false
	}
	slashed := filepath.ToSlash(file)
	return slices.ContainsFunc(patterns, func(pattern string) bool { return matches(pattern, slashed) })
}

func matches(pattern, slashed string) bool {
	if !strings.Contains(pattern, "/") {
		for part := range strings.SplitSeq(slashed, "/") {
			if ok, _ := path.Match(pattern, part); ok {
				return true
			}
		}
		return false
	}
	for end := range len(slashed) + 1 {
		if end == len(slashed) || slashed[end] == '/' {
			if ok, _ := path.Match(pattern, slashed[:end]); ok {
				return true
			}
		}
	}
	return false
}
