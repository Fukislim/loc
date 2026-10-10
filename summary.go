package main

import "slices"

type summary struct {
	languages        map[string]stats
	total            stats
	tests            stats
	skippedGenerated int
	skippedData      int
}

func summarize(files []fileCount, opts options) summary {
	s := summary{languages: map[string]stats{}}
	for _, file := range files {
		if file.generated && !opts.generated {
			s.skippedGenerated++
			continue
		}
		if !opts.data && slices.Contains(dataLanguages, file.language) {
			s.skippedData++
			continue
		}
		language := s.languages[file.language]
		language.add(file.stats)
		s.languages[file.language] = language
		s.total.add(file.stats)
		if isTestFile(file.path) {
			s.tests.add(file.stats)
		}
	}
	return s
}
