package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
)

type stats struct {
	files, lines, code, comments, blanks, complexity int
	tests                                            int // code lines in test files
}

// nonTestCode is the code outside test files, so that the Code and Tests
// columns together add up to all code.
func (s stats) nonTestCode() int {
	return s.code - s.tests
}

func (s *stats) add(other stats) {
	s.files += other.files
	s.lines += other.lines
	s.code += other.code
	s.comments += other.comments
	s.blanks += other.blanks
	s.complexity += other.complexity
	s.tests += other.tests
}

type lineKind int

const (
	blankLine lineKind = iota
	commentLine
	codeLine
)

func countSource(data []byte, lang language) stats {
	s := stats{files: 1}
	inBlock := false
	for line := range bytes.Lines(data) {
		s.lines++
		trimmed := strings.TrimSpace(string(line))
		switch classify(trimmed, lang, &inBlock) {
		case blankLine:
			s.blanks++
		case commentLine:
			s.comments++
		case codeLine:
			s.code++
			s.complexity += countBranches(trimmed, lang.branches)
		}
	}
	return s
}

func classify(line string, lang language, inBlock *bool) lineKind {
	if line == "" {
		return blankLine
	}
	for {
		if *inBlock {
			end := strings.Index(line, lang.blockEnd)
			if end < 0 {
				return commentLine
			}
			*inBlock = false
			line = strings.TrimSpace(line[end+len(lang.blockEnd):])
			if line == "" {
				return commentLine
			}
		}
		switch {
		case lang.blockStart != "" && strings.HasPrefix(line, lang.blockStart):
			*inBlock = true
			line = line[len(lang.blockStart):]
		case lang.startsLineComment(line):
			return commentLine
		default:
			return codeLine
		}
	}
}

func isBinary(data []byte) bool {
	return bytes.IndexByte(data[:min(len(data), 8000)], 0) >= 0
}

type fileCount struct {
	path      string
	language  string
	generated bool
	stats
}

func countFile(root, path string, exclude []string) (fileCount, bool, error) {
	lang, ok := detect(path)
	if !ok {
		return fileCount{}, false, nil
	}
	full := filepath.Join(root, path)
	info, err := os.Lstat(full)
	if unreadable(err) {
		return fileCount{}, false, nil
	}
	if err != nil {
		return fileCount{}, false, err
	}
	if !info.Mode().IsRegular() {
		return fileCount{}, false, nil
	}
	if isExcluded(path, exclude) {
		return fileCount{path: path, language: lang.name}, true, nil
	}
	data, err := os.ReadFile(full)
	if unreadable(err) {
		return fileCount{}, false, nil
	}
	if err != nil {
		return fileCount{}, false, err
	}
	if isBinary(data) {
		return fileCount{}, false, nil
	}
	s := countSource(data, lang)
	return fileCount{
		path:      path,
		language:  lang.name,
		generated: isGeneratedPath(path) || hasGeneratedHeader(data) || looksMinified(lang, data, s.lines),
		stats:     s,
	}, true, nil
}

func unreadable(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission)
}

func countFiles(root string, paths, exclude []string) ([]fileCount, error) {
	workers := runtime.NumCPU()
	results := make([][]fileCount, workers)
	errs := make([]error, workers)
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			for i := w; i < len(paths); i += workers {
				counted, ok, err := countFile(root, paths[i], exclude)
				if err != nil {
					errs[w] = err
					return
				}
				if ok {
					results[w] = append(results[w], counted)
				}
			}
		})
	}
	wg.Wait()
	return slices.Concat(results...), errors.Join(errs...)
}
