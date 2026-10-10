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
}

func summarize(files []fileCount, opts options) summary {
	s := summary{languages: map[string]stats{}}
	if opts.dirs > 0 {
		s.folders = map[string]folder{}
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
		if !opts.data && slices.Contains(dataLanguages, file.language) {
			s.skippedData++
			continue
		}
		s.files = append(s.files, file)
		language := s.languages[file.language]
		language.add(file.stats)
		s.languages[file.language] = language
		s.total.add(file.stats)
		if isTestFile(file.path) {
			s.tests.add(file.stats)
		}
		if s.folders != nil {
			s.addToFolder(folderOf(file.path, opts.dirs), file)
		}
		if opts.top > 0 {
			s.largest = append(s.largest, file)
		}
	}
	key := sortKeys[opts.sort]
	slices.SortFunc(s.largest, func(a, b fileCount) int {
		return cmp.Or(cmp.Compare(key(b.stats), key(a.stats)), cmp.Compare(b.code, a.code), strings.Compare(a.path, b.path))
	})
	s.largest = s.largest[:min(opts.top, len(s.largest))]
	return s
}

func (s summary) addToFolder(name string, file fileCount) {
	f := s.folders[name]
	f.addFile(file)
	s.folders[name] = f
}

func (f *folder) addFile(file fileCount) {
	if f.languages == nil {
		f.languages = map[string]int{}
	}
	f.add(file.stats)
	f.languages[file.language] += file.code
}

func folderOf(path string, depth int) string {
	parts := strings.Split(filepath.ToSlash(path), "/")
	dirs := parts[:len(parts)-1]
	if len(dirs) == 0 {
		return "./"
	}
	return strings.Join(dirs[:min(depth, len(dirs))], "/") + "/"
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
