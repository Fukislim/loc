package main

import (
	"cmp"
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

var sortKeys = map[string]func(stats) int{
	"code":       func(s stats) int { return s.code },
	"lines":      func(s stats) int { return s.lines },
	"complexity": func(s stats) int { return s.complexity },
}

type folder struct {
	stats
	languages map[string]int
}

type summary struct {
	files            []fileCount
	languages        map[string]stats
	folders          map[string]folder
	largest          []fileCount
	total            stats
	tests            stats
	skippedGenerated int
	skippedData      int
	skippedExcluded  int
	ignore           ignoreMode
}

func compareLargest(a, b fileCount, key func(stats) int) int {
	return cmp.Or(cmp.Compare(key(b.stats), key(a.stats)), cmp.Compare(b.code, a.code), strings.Compare(a.path, b.path))
}

func pushTop(heap *[]fileCount, file fileCount, limit int, key func(stats) int) {
	h := *heap
	if len(h) < limit {
		h = append(h, file)
		for i := len(h) - 1; i > 0; {
			parent := (i - 1) / 2
			if compareLargest(h[i], h[parent], key) <= 0 {
				break
			}
			h[i], h[parent] = h[parent], h[i]
			i = parent
		}
		*heap = h
		return
	}
	if compareLargest(file, h[0], key) >= 0 {
		return
	}
	h[0] = file
	for i := 0; ; {
		left, right := 2*i+1, 2*i+2
		worst := i
		if left < len(h) && compareLargest(h[left], h[worst], key) > 0 {
			worst = left
		}
		if right < len(h) && compareLargest(h[right], h[worst], key) > 0 {
			worst = right
		}
		if worst == i {
			return
		}
		h[i], h[worst] = h[worst], h[i]
		i = worst
	}
}

func summarize(files []fileCount, opts options) summary {
	s := summary{languages: map[string]stats{}}
	if opts.dirs > 0 {
		s.folders = map[string]folder{}
	}
	key := sortKeys[opts.sort]
	if opts.top > 0 {
		s.largest = make([]fileCount, 0, min(opts.top, len(files)))
	}
	for _, file := range files {
		if isExcluded(file.path, opts.exclude) {
			s.skippedExcluded++
			continue
		}
		if file.generated && !opts.generated {
			s.skippedGenerated++
			continue
		}
		if !opts.data && dataLanguageSet[file.language] {
			s.skippedData++
			continue
		}
		if file.isTest() {
			file.tests = file.code
			s.tests.add(file.stats)
		}
		s.files = append(s.files, file)
		language := s.languages[file.language]
		language.add(file.stats)
		s.languages[file.language] = language
		s.total.add(file.stats)
		if s.folders != nil {
			name := folderOf(file.path, opts.dirs)
			f := s.folders[name]
			f.addFile(file)
			s.folders[name] = f
		}
		if opts.top > 0 {
			pushTop(&s.largest, file, opts.top, key)
		}
	}
	if len(s.largest) > 1 {
		slices.SortFunc(s.largest, func(a, b fileCount) int {
			return compareLargest(a, b, key)
		})
	}
	return s
}

func (f *folder) addFile(file fileCount) {
	if f.languages == nil {
		f.languages = map[string]int{}
	}
	f.add(file.stats)
	f.languages[file.language] += file.code
}

func folderOf(path string, depth int) string {
	slashed := filepath.ToSlash(path)
	slashes := 0
	lastSlash := -1
	for i := 0; i < len(slashed); i++ {
		if slashed[i] == '/' {
			lastSlash = i
			slashes++
			if slashes == depth {
				return slashed[:i+1]
			}
		}
	}
	if lastSlash < 0 {
		return "./"
	}
	return slashed[:lastSlash+1]
}

func byCode[V any](m map[string]V, code func(V) int) []string {
	return slices.SortedFunc(maps.Keys(m), func(a, b string) int {
		return cmp.Or(cmp.Compare(code(m[b]), code(m[a])), strings.Compare(a, b))
	})
}

func (s summary) languageNames() []string {
	return byCode(s.languages, func(st stats) int { return st.code })
}

func (s summary) folderNames() []string {
	return byCode(s.folders, func(f folder) int { return f.code })
}

func (f folder) languageNames() []string {
	return byCode(f.languages, func(code int) int { return code })
}
