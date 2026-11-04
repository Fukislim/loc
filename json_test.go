package main

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestRunJSON(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, sampleFiles)
	writeFiles(t, dir, map[string]string{".gitignore": "ignored/\n.hidden/\n"})
	git(t, dir, "init", "-q")

	var got jsonReport
	if err := json.Unmarshal([]byte(runLoc(t, "--json", "--dirs", "--top=1", dir)), &got); err != nil {
		t.Fatal(err)
	}
	stats := func(files, lines, code, comments, blanks int) jsonStats {
		return jsonStats{Files: files, jsonLines: jsonLines{Lines: lines, Code: code, Comments: comments, Blanks: blanks}}
	}
	want := jsonReport{
		Target: dir,
		Languages: []jsonLanguage{
			{Name: "Go", Share: 83.3, jsonStats: stats(3, 8, 5, 1, 2), TestCode: 2},
			{Name: "Python", Share: 16.7, jsonStats: stats(1, 2, 1, 1, 0)},
		},
		Total:   stats(4, 10, 6, 2, 2),
		Tests:   jsonTests{Share: 33.3, jsonStats: stats(1, 3, 2, 0, 1)},
		Skipped: jsonSkipped{DataFiles: 1},
		Folders: []jsonFolder{
			{Path: "./", Share: 50, jsonStats: stats(2, 6, 3, 2, 1), Languages: []jsonLanguageCode{{Name: "Go", Share: 66.7, Code: 2}, {Name: "Python", Share: 33.3, Code: 1}}},
			{Path: "lib/", Share: 50, jsonStats: stats(2, 4, 3, 0, 1), TestCode: 2, Languages: []jsonLanguageCode{{Name: "Go", Share: 100, Code: 3}}},
		},
		LargestFiles: []jsonFile{{Path: "lib/util_test.go", Language: "Go", jsonLines: jsonLines{Lines: 3, Code: 2, Blanks: 1}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("JSON report mismatch\ngot:  %+v\nwant: %+v", got, want)
	}
}

func TestRunJSONEmptyAndWithoutOptionalSections(t *testing.T) {
	out := runLoc(t, "-j", t.TempDir())
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(out), &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields["languages"]) != "[]" {
		t.Errorf("languages = %s, want []", fields["languages"])
	}
	for _, key := range []string{"folders", "largest_files"} {
		if _, ok := fields[key]; ok {
			t.Errorf("%s present without its option:\n%s", key, out)
		}
	}
}
