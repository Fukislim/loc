package main

import (
	"path/filepath"
	"slices"
	"strings"
)

var testDirs = []string{"test", "tests", "__tests__", "spec", "specs", "testdata", "e2e"}

var testSuffixes = []string{"_test", "_spec", ".test", ".spec", "Test", "Tests", "Spec"}

func isTestFile(path string) bool {
	parts := strings.Split(filepath.ToSlash(path), "/")
	dirs, name := parts[:len(parts)-1], parts[len(parts)-1]
	if slices.ContainsFunc(dirs, func(dir string) bool { return slices.Contains(testDirs, strings.ToLower(dir)) }) {
		return true
	}
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	return name == "conftest.py" ||
		strings.HasPrefix(stem, "test_") ||
		slices.ContainsFunc(testSuffixes, func(suffix string) bool { return strings.HasSuffix(stem, suffix) })
}
