package main

import (
	"path/filepath"
	"slices"
	"strings"
)

var testDirs = []string{"test", "tests", "__tests__", "spec", "specs", "testdata", "e2e"}

var testSuffixes = []string{"_test", "_spec", ".test", ".spec", "Test", "Tests", "Spec"}

func isTestDir(dir string) bool {
	for _, candidate := range testDirs {
		if strings.EqualFold(dir, candidate) {
			return true
		}
	}
	return false
}

func isTestFile(path string) bool {
	rest := filepath.ToSlash(path)
	for {
		dir, after, ok := strings.Cut(rest, "/")
		if !ok {
			break
		}
		if isTestDir(dir) {
			return true
		}
		rest = after
	}
	name := rest
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	return name == "conftest.py" ||
		strings.HasPrefix(stem, "test_") ||
		slices.ContainsFunc(testSuffixes, func(suffix string) bool { return strings.HasSuffix(stem, suffix) })
}
