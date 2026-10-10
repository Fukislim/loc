package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"runtime"
	"strings"
	"sync"
)

type stats struct {
	files, lines, code, comments, blanks int
}

func (s *stats) add(other stats) {
	s.files += other.files
	s.lines += other.lines
	s.code += other.code
	s.comments += other.comments
	s.blanks += other.blanks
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
		switch classify(strings.TrimSpace(string(line)), lang, &inBlock) {
		case blankLine:
			s.blanks++
		case commentLine:
			s.comments++
		case codeLine:
			s.code++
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

func countFile(path string, lang language) (stats, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return stats{}, nil
	}
	if err != nil {
		return stats{}, err
	}
	if !info.Mode().IsRegular() {
		return stats{}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return stats{}, err
	}
	if isBinary(data) {
		return stats{}, nil
	}
	return countSource(data, lang), nil
}

func countFiles(paths []string) (map[string]stats, error) {
	workers := runtime.NumCPU()
	partials := make([]map[string]stats, workers)
	errs := make([]error, workers)
	var wg sync.WaitGroup
	for w := range workers {
		partials[w] = map[string]stats{}
		wg.Go(func() {
			for i := w; i < len(paths); i += workers {
				lang, ok := detect(paths[i])
				if !ok {
					continue
				}
				s, err := countFile(paths[i], lang)
				if err != nil {
					errs[w] = err
					return
				}
				if s.files == 0 {
					continue
				}
				total := partials[w][lang.name]
				total.add(s)
				partials[w][lang.name] = total
			}
		})
	}
	wg.Wait()

	merged := map[string]stats{}
	for _, partial := range partials {
		for name, s := range partial {
			total := merged[name]
			total.add(s)
			merged[name] = total
		}
	}
	return merged, errors.Join(errs...)
}
