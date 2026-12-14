package main

import (
	"bytes"
	"math"
)

var wordBytes = func() [256]bool {
	var t [256]bool
	t['_'] = true
	for c := byte('a'); c <= 'z'; c++ {
		t[c] = true
	}
	for c := byte('A'); c <= 'Z'; c++ {
		t[c] = true
	}
	for c := byte('0'); c <= '9'; c++ {
		t[c] = true
	}
	return t
}()

type branchMatcher struct {
	hasAnd    bool
	hasOr     bool
	hasArrow  bool
	prefix    byte
	firstByte [256]bool
	words     [][]byte
	prefixed  [][]byte
	minLen    int
	maxLen    int
	fallback  [][]byte
}

func compileBranchMatcher(keywords []string) *branchMatcher {
	if len(keywords) == 0 {
		return nil
	}
	m := &branchMatcher{minLen: math.MaxInt}
	for _, kw := range keywords {
		b := []byte(kw)
		switch {
		case kw == "&&":
			m.hasAnd = true
		case kw == "||":
			m.hasOr = true
		case kw == "=>":
			m.hasArrow = true
		case allWordBytes(b):
			m.words = append(m.words, b)
			m.firstByte[b[0]] = true
			m.minLen = min(m.minLen, len(b))
			m.maxLen = max(m.maxLen, len(b))
		case len(b) > 1 && !wordBytes[b[0]] && allWordBytes(b[1:]) && (m.prefix == 0 || m.prefix == b[0]):
			m.prefix = b[0]
			m.prefixed = append(m.prefixed, b[1:])
		default:
			m.fallback = append(m.fallback, b)
		}
	}
	return m
}

func allWordBytes(b []byte) bool {
	if len(b) == 0 {
		return false
	}
	for _, c := range b {
		if !wordBytes[c] {
			return false
		}
	}
	return true
}

func (m *branchMatcher) count(line []byte) int {
	if m == nil {
		return 0
	}
	n := 0
	for i := 0; i < len(line); {
		c := line[i]
		if wordBytes[c] {
			start := i
			i++
			for i < len(line) && wordBytes[line[i]] {
				i++
			}
			wlen := i - start
			if m.firstByte[c] && wlen >= m.minLen && wlen <= m.maxLen {
				tok := line[start:i]
				for _, kw := range m.words {
					if len(kw) == wlen && bytes.Equal(tok, kw) {
						n++
						break
					}
				}
			}
			continue
		}
		if m.prefix != 0 && c == m.prefix && (i == 0 || !wordBytes[line[i-1]]) {
			j := i + 1
			for j < len(line) && wordBytes[line[j]] {
				j++
			}
			if j > i+1 {
				tok := line[i+1 : j]
				for _, kw := range m.prefixed {
					if bytes.Equal(tok, kw) {
						n++
						break
					}
				}
			}
			i++
			continue
		}
		if c == '&' && m.hasAnd && i+1 < len(line) && line[i+1] == '&' {
			n++
			i += 2
			continue
		}
		if c == '|' && m.hasOr && i+1 < len(line) && line[i+1] == '|' {
			n++
			i += 2
			continue
		}
		if c == '=' && m.hasArrow && i+1 < len(line) && line[i+1] == '>' {
			n++
			i += 2
			continue
		}
		i++
	}
	for _, kw := range m.fallback {
		n += countKeywordBytes(line, kw)
	}
	return n
}

func countKeywordBytes(line, keyword []byte) int {
	if !wordBytes[keyword[len(keyword)-1]] {
		return bytes.Count(line, keyword)
	}
	n := 0
	for from := 0; ; {
		at := bytes.Index(line[from:], keyword)
		if at < 0 {
			return n
		}
		start, end := from+at, from+at+len(keyword)
		if (start == 0 || !wordBytes[line[start-1]]) && (end == len(line) || !wordBytes[line[end]]) {
			n++
		}
		from = end
	}
}
