package main

import (
	"encoding/json"
	"io"
	"math"
	"path/filepath"
)

type jsonLines struct {
	Lines      int `json:"lines"`
	Code       int `json:"code"`
	Comments   int `json:"comments"`
	Blanks     int `json:"blanks"`
	Complexity int `json:"complexity"`
}

type jsonStats struct {
	Files int `json:"files"`
	jsonLines
}

type jsonLanguage struct {
	Name  string  `json:"name"`
	Share float64 `json:"share"`
	jsonStats
	TestCode int `json:"test_code"`
}

type jsonLanguageCode struct {
	Name  string  `json:"name"`
	Share float64 `json:"share"`
	Code  int     `json:"code"`
}

type jsonFolder struct {
	Path  string  `json:"path"`
	Share float64 `json:"share"`
	jsonStats
	TestCode  int                `json:"test_code"`
	Languages []jsonLanguageCode `json:"languages"`
}

type jsonFile struct {
	Path     string `json:"path"`
	Language string `json:"language"`
	jsonLines
}

type jsonTests struct {
	Share float64 `json:"share"`
	jsonStats
}

type jsonSkipped struct {
	GeneratedFiles int `json:"generated_files"`
	DataFiles      int `json:"data_files"`
	ExcludedFiles  int `json:"excluded_files"`
}

type jsonReport struct {
	Target       string         `json:"target"`
	Languages    []jsonLanguage `json:"languages"`
	Total        jsonStats      `json:"total"`
	Tests        jsonTests      `json:"tests"`
	Skipped      jsonSkipped    `json:"skipped"`
	Folders      []jsonFolder   `json:"folders,omitempty"`
	LargestFiles []jsonFile     `json:"largest_files,omitempty"`
}

func renderJSON(w io.Writer, target string, s summary) error {
	report := jsonReport{
		Target:    target,
		Languages: []jsonLanguage{},
		Total:     toJSONStats(s.total),
		Tests:     jsonTests{Share: share(s.tests.code, s.total.code), jsonStats: toJSONStats(s.tests)},
		Skipped:   jsonSkipped{GeneratedFiles: s.skippedGenerated, DataFiles: s.skippedData, ExcludedFiles: s.skippedExcluded},
	}
	for _, name := range s.languageNames() {
		language := s.languages[name]
		report.Languages = append(report.Languages, jsonLanguage{Name: name, Share: share(language.code, s.total.code), jsonStats: toJSONStats(language), TestCode: language.tests})
	}
	for _, path := range s.folderNames() {
		f := s.folders[path]
		folder := jsonFolder{Path: path, Share: share(f.code, s.total.code), Languages: []jsonLanguageCode{}, jsonStats: toJSONStats(f.stats), TestCode: f.tests}
		for _, name := range f.languageNames() {
			folder.Languages = append(folder.Languages, jsonLanguageCode{Name: name, Share: share(f.languages[name], f.code), Code: f.languages[name]})
		}
		report.Folders = append(report.Folders, folder)
	}
	for _, file := range s.largest {
		report.LargestFiles = append(report.LargestFiles, jsonFile{Path: filepath.ToSlash(file.path), Language: file.language, jsonLines: toJSONLines(file.stats)})
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}

func toJSONLines(s stats) jsonLines {
	return jsonLines{Lines: s.lines, Code: s.code, Comments: s.comments, Blanks: s.blanks, Complexity: s.complexity}
}

func toJSONStats(s stats) jsonStats {
	return jsonStats{Files: s.files, jsonLines: toJSONLines(s)}
}

func share(part, total int) float64 {
	if total == 0 {
		return 0
	}
	return math.Round(float64(part)*1000/float64(total)) / 10
}
