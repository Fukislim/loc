package main

import "strings"

func countBranches(line string, keywords []string) int {
	n := 0
	for _, keyword := range keywords {
		n += countKeyword(line, keyword)
	}
	return n
}

func countKeyword(line, keyword string) int {
	if !isWordByte(keyword[len(keyword)-1]) {
		return strings.Count(line, keyword)
	}
	n := 0
	for from := 0; ; {
		at := strings.Index(line[from:], keyword)
		if at < 0 {
			return n
		}
		start, end := from+at, from+at+len(keyword)
		if (start == 0 || !isWordByte(line[start-1])) && (end == len(line) || !isWordByte(line[end])) {
			n++
		}
		from = end
	}
}

func isWordByte(c byte) bool {
	return c == '_' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9'
}
