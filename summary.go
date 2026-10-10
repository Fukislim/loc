package main

type summary struct {
	languages        map[string]stats
	total            stats
	skippedGenerated int
}

func summarize(files []fileCount, opts options) summary {
	s := summary{languages: map[string]stats{}}
	for _, file := range files {
		if file.generated && !opts.generated {
			s.skippedGenerated++
			continue
		}
		language := s.languages[file.language]
		language.add(file.stats)
		s.languages[file.language] = language
		s.total.add(file.stats)
	}
	return s
}
