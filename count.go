package main

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
)

type stats struct {
	files, lines, code, comments, blanks, complexity int
	tests                                            int
}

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

const (
	initReadBuf = 64 * 1024
	maxReuseBuf = 1024 * 1024
	binaryProbe = 8000
	workChunk   = 16
)

const (
	testUnknown uint8 = iota
	testFalse
	testTrue
)

func countSource(data []byte, lang language) stats {
	return countSourceWith(data, &lang, true)
}

func countSourceWith(data []byte, lang *language, needComplexity bool) stats {
	s := stats{files: 1}
	inBlock := false
	matcher := lang.matcher
	if !needComplexity {
		matcher = nil
	}
	for len(data) > 0 {
		var line []byte
		if nl := bytes.IndexByte(data, '\n'); nl >= 0 {
			line, data = data[:nl], data[nl+1:]
		} else {
			line, data = data, nil
		}
		s.lines++
		trimmed := bytes.TrimSpace(line)
		switch classifyBytes(trimmed, lang, &inBlock) {
		case blankLine:
			s.blanks++
		case commentLine:
			s.comments++
		case codeLine:
			s.code++
			if matcher != nil {
				s.complexity += matcher.count(trimmed)
			}
		}
	}
	return s
}

func classifyBytes(line []byte, lang *language, inBlock *bool) lineKind {
	if len(line) == 0 {
		return blankLine
	}
	for {
		if *inBlock {
			end := bytes.Index(line, lang.blockEndBytes)
			if end < 0 {
				return commentLine
			}
			*inBlock = false
			line = bytes.TrimSpace(line[end+len(lang.blockEndBytes):])
			if len(line) == 0 {
				return commentLine
			}
		}
		switch {
		case len(lang.blockStartBytes) > 0 && bytes.HasPrefix(line, lang.blockStartBytes):
			*inBlock = true
			line = line[len(lang.blockStartBytes):]
		case lang.startsLineCommentBytes(line):
			return commentLine
		default:
			return codeLine
		}
	}
}

func isBinary(data []byte) bool {
	return bytes.IndexByte(data[:min(len(data), binaryProbe)], 0) >= 0
}

type fileCount struct {
	path      string
	language  string
	generated bool
	testState uint8
	stats
}

func (f fileCount) isTest() bool {
	if f.testState != testUnknown {
		return f.testState == testTrue
	}
	return isTestFile(f.path)
}

func classifyTestState(path string) uint8 {
	if isTestFile(path) {
		return testTrue
	}
	return testFalse
}

func countFile(root, path string, exclude []string, regularKnown, needComplexity, needGenerated bool, scratch *[]byte) (fileCount, bool, error) {
	lang, ok := detect(path)
	if !ok {
		return fileCount{}, false, nil
	}
	full := filepath.Join(root, path)
	sizeHint := int64(-1)
	if !regularKnown {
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
		sizeHint = info.Size()
	}
	if isExcluded(path, exclude) {
		return fileCount{path: path, language: lang.name, testState: classifyTestState(path)}, true, nil
	}
	data, binary, err := readFileInto(full, sizeHint, *scratch)
	if cap(data) <= maxReuseBuf {
		*scratch = data[:0]
	}
	if unreadable(err) {
		return fileCount{}, false, nil
	}
	if err != nil {
		return fileCount{}, false, err
	}
	if binary {
		return fileCount{}, false, nil
	}
	s := countSourceWith(data, &lang, needComplexity)
	generated := false
	if needGenerated {
		generated = isGeneratedPath(path) || looksMinified(lang, data, s.lines) || hasGeneratedHeader(data)
	}
	return fileCount{
		path:      path,
		language:  lang.name,
		generated: generated,
		testState: classifyTestState(path),
		stats:     s,
	}, true, nil
}

func readFileInto(path string, sizeHint int64, buf []byte) (data []byte, binary bool, err error) {
	f, err := os.Open(path)
	if err != nil {
		return buf[:0], false, err
	}
	defer f.Close()

	if cap(buf) < initReadBuf {
		buf = make([]byte, 0, initReadBuf)
	}
	if sizeHint > 0 && sizeHint <= maxReuseBuf && int(sizeHint)+1 > cap(buf) {
		buf = make([]byte, 0, int(sizeHint)+1)
	}

	b := buf[:cap(buf)]
	total := 0
	checkedBinary := false
	for {
		if total == len(b) {
			if sizeHint < 0 {
				if info, serr := f.Stat(); serr == nil {
					sizeHint = info.Size()
				} else {
					sizeHint = 0
				}
			}
			nextCap := len(b) * 2
			if sizeHint > int64(total) && int(sizeHint)+1 > nextCap {
				nextCap = int(sizeHint) + 1
			}
			grown := make([]byte, nextCap)
			copy(grown, b[:total])
			b = grown
		}
		n, rerr := f.Read(b[total:])
		total += n
		if !checkedBinary && (total >= binaryProbe || rerr == io.EOF) {
			if isBinary(b[:total]) {
				return b[:total], true, nil
			}
			checkedBinary = true
		}
		if rerr == io.EOF {
			return b[:total], false, nil
		}
		if rerr != nil {
			return b[:0], false, rerr
		}
	}
}

func unreadable(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission)
}

func countFiles(list fileList, exclude []string, needComplexity, needGenerated bool) ([]fileCount, error) {
	n := len(list.paths)
	if n == 0 {
		return nil, nil
	}
	workers := min(runtime.NumCPU(), max(1, (n+workChunk-1)/workChunk))
	results := make([][]fileCount, workers)
	errs := make([]error, workers)
	var next atomic.Int64
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			scratch := make([]byte, 0, initReadBuf)
			for {
				start := int(next.Add(workChunk) - workChunk)
				if start >= n {
					return
				}
				end := min(start+workChunk, n)
				for i := start; i < end; i++ {
					counted, ok, err := countFile(list.root, list.paths[i], exclude, list.regularKnown, needComplexity, needGenerated, &scratch)
					if err != nil {
						errs[w] = err
						return
					}
					if ok {
						results[w] = append(results[w], counted)
					}
				}
			}
		})
	}
	wg.Wait()
	return slices.Concat(results...), errors.Join(errs...)
}
