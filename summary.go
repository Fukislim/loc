package main

type summary struct {
	languages map[string]stats
	total     stats
}

func summarize(files []fileCount) summary {
	s := summary{languages: map[string]stats{}}
	for _, file := range files {
		language := s.languages[file.language]
		language.add(file.stats)
		s.languages[file.language] = language
		s.total.add(file.stats)
	}
	return s
}
