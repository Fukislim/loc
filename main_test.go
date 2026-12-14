package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"unicode/utf8"
)

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// fileURL turns a local folder into a file:// URL git can clone, also on
// Windows, where C:\tmp\x becomes file:///C:/tmp/x.
func fileURL(dir string) string {
	slashed := filepath.ToSlash(dir)
	if !strings.HasPrefix(slashed, "/") {
		slashed = "/" + slashed
	}
	return "file://" + slashed
}

func runLoc(t *testing.T, args ...string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if err := run(args, &stdout, &stderr); err != nil {
		t.Fatalf("run(%v): %v\n%s", args, err, stderr.String())
	}
	return stdout.String()
}

var sampleFiles = map[string]string{
	"main.go":          "package main\n\n// entry\nfunc main() {}\n",
	"lib/util.go":      "package lib\n",
	"lib/util_test.go": "package lib\n\nfunc TestX() {}\n",
	"script.py":        "# hi\nprint(1)\n",
	"README.md":        "# Title\n",
	"LICENSE":          "MIT\n",
	"logo.go":          "\x00\x01binary",
	".hidden/x.go":     "package x\n",
	"ignored/big.go":   "package big\nvar a = 1\nvar b = 2\n",
}

const sampleTable = `Language   Share     Files     Lines      Code  Comments    Blanks     Tests
────────────────────────────────────────────────────────────────────────────
Go         83.3%         3         8         3         1         2   2 (40%)
Python     16.7%         1         2         1         1         0         0
────────────────────────────────────────────────────────────────────────────
Total     100.0%         4        10         4         2         2   2 (33%)

Ignore   .gitignore found
Skipped  1 data and docs file (-d)
Help     loc -h for more info and all flags
`

const sampleTableOutsideGit = `Language   Share     Files     Lines      Code  Comments    Blanks     Tests
────────────────────────────────────────────────────────────────────────────
Go         83.3%         3         8         3         1         2   2 (40%)
Python     16.7%         1         2         1         1         0         0
────────────────────────────────────────────────────────────────────────────
Total     100.0%         4        10         4         2         2   2 (33%)

Ignore   not a git repo — only hidden, node_modules and (.)venv skipped
Skipped  1 data and docs file (-d)
Help     loc -h for more info and all flags
`

const sampleTableWithData = `Language   Share     Files     Lines      Code  Comments    Blanks     Tests
────────────────────────────────────────────────────────────────────────────
Go         71.4%         3         8         3         1         2   2 (40%)
Markdown   14.3%         1         1         1         0         0         0
Python     14.3%         1         2         1         1         0         0
────────────────────────────────────────────────────────────────────────────
Total     100.0%         5        11         5         2         2   2 (29%)

Ignore   .gitignore found
Help     loc -h for more info and all flags
`

func TestRunGitRepoRespectsGitignore(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, sampleFiles)
	writeFiles(t, dir, map[string]string{".gitignore": "ignored/\n.hidden/\n"})
	git(t, dir, "init", "-q")

	if got := runLoc(t, dir); got != sampleTable {
		t.Errorf("output mismatch\ngot:\n%s\nwant:\n%s", got, sampleTable)
	}
}

func TestRunDataIncludesDataAndDocsLanguages(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, sampleFiles)
	writeFiles(t, dir, map[string]string{".gitignore": "ignored/\n.hidden/\n"})
	git(t, dir, "init", "-q")

	for _, flag := range []string{"-d", "--data"} {
		if got := runLoc(t, flag, dir); got != sampleTableWithData {
			t.Errorf("%s output mismatch\ngot:\n%s\nwant:\n%s", flag, got, sampleTableWithData)
		}
	}
}

func TestRunWithoutTargetCountsUncommittedWorkInCurrentFolder(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{".gitignore": "ignored/\n.hidden/\n", "lib/util.go": sampleFiles["lib/util.go"]})
	git(t, dir, "init", "-q")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "init")
	writeFiles(t, dir, sampleFiles)
	t.Chdir(dir)

	if got := runLoc(t); got != sampleTable {
		t.Errorf("output mismatch\ngot:\n%s\nwant:\n%s", got, sampleTable)
	}
}

func TestRunFolderIgnoredByEnclosingRepo(t *testing.T) {
	outer := t.TempDir()
	writeFiles(t, outer, map[string]string{".gitignore": "vendored/\n"})
	git(t, outer, "init", "-q")
	inner := filepath.Join(outer, "vendored")
	writeFiles(t, inner, sampleFiles)
	writeFiles(t, inner, map[string]string{".gitignore": "ignored/\n"})
	if err := os.RemoveAll(filepath.Join(inner, "ignored")); err != nil {
		t.Fatal(err)
	}

	if got := runLoc(t, inner); got != sampleTableOutsideGit {
		t.Errorf("output mismatch\ngot:\n%s\nwant:\n%s", got, sampleTableOutsideGit)
	}
}

func TestRunPlainDirectorySkipsHiddenEntries(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{}
	for name, content := range sampleFiles {
		if !strings.HasPrefix(name, "ignored/") {
			files[name] = content
		}
	}
	writeFiles(t, dir, files)

	if got := runLoc(t, dir); got != sampleTableOutsideGit {
		t.Errorf("output mismatch\ngot:\n%s\nwant:\n%s", got, sampleTableOutsideGit)
	}
}

func TestRunClonesRemoteRepository(t *testing.T) {
	origin := t.TempDir()
	writeFiles(t, origin, sampleFiles)
	writeFiles(t, origin, map[string]string{".gitignore": "ignored/\n.hidden/\n"})
	git(t, origin, "init", "-q")
	git(t, origin, "add", ".")
	git(t, origin, "commit", "-q", "-m", "init")

	var stdout, stderr bytes.Buffer
	if err := run([]string{fileURL(origin)}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if got := stdout.String(); got != sampleTable {
		t.Errorf("output mismatch\ngot:\n%s\nwant:\n%s", got, sampleTable)
	}
	if want := "loc: cloning " + fileURL(origin) + "\n"; stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
}

func TestRunSkipsUnreadableFilesAndFolders(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("chmod cannot make files unreadable on Windows or for root")
	}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"main.go": "package main\n", "locked.go": "package main\n", "locked/x.go": "package x\n"})
	for _, name := range []string{"locked.go", "locked"} {
		path := filepath.Join(dir, name)
		if err := os.Chmod(path, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Chmod(path, 0o755) })
	}
	for _, args := range [][]string{{dir}, {"-a", dir}} {
		if got := runLoc(t, args...); !strings.Contains(got, "Total     100.0%         1         1         1") {
			t.Errorf("loc %v should count only main.go:\n%s", args, got)
		}
	}
}

func TestRunFollowsSymlinkedTarget(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"real/main.go": "package main\n"})
	links := t.TempDir()
	for _, name := range []string{"folder", "file.go"} {
		target := filepath.Join(dir, "real")
		if name == "file.go" {
			target = filepath.Join(target, "main.go")
		}
		if err := os.Symlink(target, filepath.Join(links, name)); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{filepath.Join(links, "folder")}, {"-a", filepath.Join(links, "folder")}, {filepath.Join(links, "file.go")}} {
		if got := runLoc(t, args...); !strings.Contains(got, "Total     100.0%         1         1         1") {
			t.Errorf("loc %v should count main.go through the link:\n%s", args, got)
		}
	}
}

func TestRunEmptyDirectory(t *testing.T) {
	got := runLoc(t, t.TempDir())
	wantSuffix := "Total       0.0%         0         0         0         0         0         0\n\nIgnore   not a git repo — only hidden, node_modules and (.)venv skipped\nHelp     loc -h for more info and all flags\n"
	if !strings.HasSuffix(got, wantSuffix) {
		t.Errorf("unexpected output:\n%s", got)
	}
}

func TestRunErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"missing local path", []string{"does-not-exist"}, "no such file or directory"},
		{"too many targets", []string{"a", "b"}, "at most one target"},
		{"unknown flag", []string{"-q"}, "flag provided but not defined"},
		{"zero folder depth", []string{"--dirs=0"}, "want a positive number"},
		{"folder depth not a number", []string{"--dirs=deep"}, "want a positive number"},
		{"negative top", []string{"--top=-1"}, "want a positive number"},
		{"number after flag without =", []string{"--top", "5"}, "write --top=5"},
		{"unknown sort key", []string{"--sort=size"}, "--sort must be code, lines or complexity"},
		{"tui with json", []string{"--tui", "--json"}, "can't be combined"},
		{"short tui with json", []string{"-t", "-j"}, "can't be combined"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			err := run(tt.args, &stdout, &stderr)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("run(%v) error = %v, want containing %q", tt.args, err, tt.want)
			}
		})
	}
}

const allFilesTable = `Language   Share     Files     Lines      Code  Comments    Blanks     Tests
────────────────────────────────────────────────────────────────────────────
Go         90.0%         5        12         7         1         2   2 (22%)
Python     10.0%         1         2         1         1         0         0
────────────────────────────────────────────────────────────────────────────
Total     100.0%         6        14         8         2         2   2 (20%)

Ignore   off (-a, counting all files)
Skipped  1 data and docs file (-d)
Help     loc -h for more info and all flags
`

func TestRunAllCountsIgnoredAndHiddenFiles(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, sampleFiles)
	writeFiles(t, dir, map[string]string{".gitignore": "ignored/\n.hidden/\n"})
	git(t, dir, "init", "-q")
	writeFiles(t, dir, map[string]string{".git/stray.go": "package stray\n"})

	tests := []struct {
		name string
		args []string
	}{
		{"short flag", []string{"-a", dir}},
		{"long flag", []string{"--all", dir}},
		{"flag after target", []string{dir, "-a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := runLoc(t, tt.args...); got != allFilesTable {
				t.Errorf("output mismatch\ngot:\n%s\nwant:\n%s", got, allFilesTable)
			}
		})
	}
}

func TestRunHelp(t *testing.T) {
	for _, arg := range []string{"-h", "--help"} {
		t.Run(arg, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if err := run([]string{arg}, &stdout, &stderr); err != nil {
				t.Fatalf("run(%s): %v", arg, err)
			}
			help := stderr.String()
			for _, want := range []string{"loc [options] [target]", "-a, --all", "-g, --generated", "-d, --data", "-x, --exclude", "--dirs[=N]", "--top[=N]", "--sort=KEY", "-t, --tui", "NO_COLOR"} {
				if !strings.Contains(help, want) {
					t.Errorf("help is missing %q:\n%s", want, help)
				}
			}
			for line := range strings.Lines(help) {
				if width := utf8.RuneCountInString(strings.TrimSuffix(line, "\n")); width > 79 {
					t.Errorf("help line is %d columns, want at most 79: %q", width, line)
				}
			}
		})
	}
}

func TestRunSingleFile(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, sampleFiles)
	got := runLoc(t, filepath.Join(dir, "main.go"))
	if !strings.Contains(got, "Go        100.0%         1         4         2         1         1         0\n") {
		t.Errorf("unexpected output:\n%s", got)
	}
}

func TestRunSkipsGeneratedFiles(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"main.go":           "package main\n",
		"api.pb.go":         "// Code generated by protoc-gen-go. DO NOT EDIT.\npackage api\n",
		"web/app.min.js":    "var a=1;\n",
		"web/bundle.js":     strings.Repeat("x", 400) + "\n",
		"package-lock.json": "{\n}\n",
		"docs/schema.go":    "package docs\n",
		"third/lib.go":      "package lib\n",
		".gitattributes":    "docs/schema.go linguist-generated\nthird/** linguist-vendored\n",
	})
	git(t, dir, "init", "-q")

	got := runLoc(t, dir)
	if !regexp.MustCompile(`Total\s+100\.0%\s+1\s+1\s+1\s`).MatchString(got) {
		t.Errorf("expected only main.go to be counted:\n%s", got)
	}
	if !strings.HasSuffix(got, "\n\nIgnore   .gitignore not found — only node_modules and (.)venv skipped\nSkipped  6 generated files (-g)\nHelp     loc -h for more info and all flags\n") {
		t.Errorf("expected notes about missing .gitignore and 6 skipped files:\n%s", got)
	}

	got = runLoc(t, "-g", "-d", dir)
	if !regexp.MustCompile(`Total\s+100\.0%\s+7\s+9\s+8\s`).MatchString(got) || strings.Contains(got, "Skipped") {
		t.Errorf("expected -g -d to count all 7 files:\n%s", got)
	}
}

const sampleFolders = `
Folder     Share     Files     Lines      Code  Comments    Blanks     Tests  Languages
─────────────────────────────────────────────────────────────────────────────────────────
./         50.0%         2         6         3         2         1         0  Go 66.7% +1
lib/       50.0%         2         4         1         0         1   2 (67%)  Go 100.0%
─────────────────────────────────────────────────────────────────────────────────────────
`

func TestRunDirs(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, sampleFiles)
	writeFiles(t, dir, map[string]string{".gitignore": "ignored/\n.hidden/\n"})
	git(t, dir, "init", "-q")

	for _, args := range [][]string{{"--dirs", dir}, {dir, "--dirs=1"}} {
		got := runLoc(t, args...)
		if !strings.Contains(got, sampleFolders) {
			t.Errorf("run(%v) is missing the folder table\ngot:\n%s\nwant it to contain:\n%s", args, got, sampleFolders)
		}
	}
	if got := runLoc(t, dir); strings.Contains(got, "Folder") {
		t.Errorf("folder table shown without --dirs:\n%s", got)
	}
}

const sampleLargest = `
File              Language     Lines      Code  Comments    Blanks  Complexity
──────────────────────────────────────────────────────────────────────────────
lib/util_test.go  Go               3         2         0         1           0
main.go           Go               4         2         1         1           0
──────────────────────────────────────────────────────────────────────────────
`

func TestRunTop(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, sampleFiles)
	writeFiles(t, dir, map[string]string{".gitignore": "ignored/\n.hidden/\n"})
	git(t, dir, "init", "-q")

	if got := runLoc(t, "--top=2", dir); !strings.Contains(got, sampleLargest) {
		t.Errorf("missing largest files table\ngot:\n%s\nwant it to contain:\n%s", got, sampleLargest)
	}
	got := runLoc(t, "--top", dir)
	if rows := strings.Count(got, "  Go  ") + strings.Count(got, "  Python  "); rows != 4 {
		t.Errorf("--top lists %d files, want all 4 counted files (default limit 10):\n%s", rows, got)
	}
}

func TestRunExclude(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, sampleFiles)
	writeFiles(t, dir, map[string]string{".gitignore": "ignored/\n.hidden/\n", "lib/notes.txt": "not code\n"})
	git(t, dir, "init", "-q")

	for _, args := range [][]string{{"-x", "lib", dir}, {dir, "--exclude=lib/"}, {"-x", "*.py", "-x", "lib", dir}} {
		got := runLoc(t, args...)
		if strings.Contains(got, "lib/") || !strings.Contains(got, "excluded file") {
			t.Errorf("run(%v) did not exclude as expected:\n%s", args, got)
		}
	}
	got := runLoc(t, "-x", "lib,*.py", dir)
	if !regexp.MustCompile(`Total\s+100\.0%\s+1\s`).MatchString(got) || !strings.Contains(got, "Skipped  3 excluded files (-x) · 1 data and docs file (-d)") {
		t.Errorf("expected only main.go to remain:\n%s", got)
	}
}

func TestRunExcludeCountsOnlyFilesTheTUIWouldCount(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"main.go": "package main\n", "evals/a.go": "package a\n", "evals/gone.go": "package a\n"})
	if err := os.Symlink("a.go", filepath.Join(dir, "evals", "link.go")); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "init", "-q")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "init")
	if err := os.Remove(filepath.Join(dir, "evals", "gone.go")); err != nil {
		t.Fatal(err)
	}

	if got := runLoc(t, "-x", "evals", dir); !strings.Contains(got, "Skipped  1 excluded file (-x)") {
		t.Errorf("only evals/a.go should count as excluded:\n%s", got)
	}
	files, _, err := collect(dir, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if n := summarize(files, options{exclude: []string{"evals"}, sort: "code"}).skippedExcluded; n != 1 {
		t.Errorf("the TUI counts %d excluded files, want 1", n)
	}
}

func TestRunClonesBranch(t *testing.T) {
	origin := t.TempDir()
	writeFiles(t, origin, map[string]string{"main.go": "package main\n"})
	git(t, origin, "init", "-q", "-b", "main")
	git(t, origin, "add", ".")
	git(t, origin, "commit", "-q", "-m", "init")
	git(t, origin, "checkout", "-q", "-b", "feature/extra")
	writeFiles(t, origin, map[string]string{"extra.py": "print(1)\n"})
	git(t, origin, "add", ".")
	git(t, origin, "commit", "-q", "-m", "extra")
	git(t, origin, "checkout", "-q", "main")

	if got := runLoc(t, fileURL(origin)); strings.Contains(got, "Python") {
		t.Errorf("default branch should not contain Python:\n%s", got)
	}
	if got := runLoc(t, fileURL(origin)+"@feature/extra"); !strings.Contains(got, "Python") {
		t.Errorf("branch feature/extra should contain Python:\n%s", got)
	}
	var stdout, stderr bytes.Buffer
	err := run([]string{fileURL(origin) + "@missing"}, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "at missing") {
		t.Errorf("missing branch error = %v, want it to name the branch", err)
	}
}

func TestRunLongProseLinesAreNotMinified(t *testing.T) {
	dir := t.TempDir()
	paragraph := strings.Repeat("A long handwritten paragraph on a single line. ", 20)
	writeFiles(t, dir, map[string]string{"DECISIONS.md": "# Decisions\n\n" + paragraph + "\n\n" + paragraph + "\n"})

	got := runLoc(t, "-d", dir)
	if !strings.Contains(got, "Markdown") || strings.Contains(got, "generated") {
		t.Errorf("long Markdown paragraphs were treated as minified:\n%s", got)
	}
}

func TestRunSortByComplexity(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"long.go":    "package main\n\n" + strings.Repeat("var _ = 1\n", 9),
		"branchy.go": "package main\n\nfunc f(a, b bool) {\n\tif a && b {\n\t\tfor {\n\t\t}\n\t}\n}\n",
	})

	byCode := runLoc(t, "--top", dir)
	if strings.Index(byCode, "branchy.go") < strings.Index(byCode, "long.go") {
		t.Errorf("--top should list long.go (more code) first:\n%s", byCode)
	}
	for _, args := range [][]string{{"--top", "--sort=complexity", dir}, {"--sort=complexity", dir}} {
		got := runLoc(t, args...)
		if !strings.Contains(got, "Complexity") || strings.Index(got, "branchy.go") > strings.Index(got, "long.go") {
			t.Errorf("run(%v) should list branchy.go (complexity 3) first:\n%s", args, got)
		}
		if !regexp.MustCompile(`branchy\.go\s+Go\s+8\s+7\s+0\s+1\s+3\n`).MatchString(got) {
			t.Errorf("run(%v) should show complexity 3 for branchy.go:\n%s", args, got)
		}
	}
}

func TestRunSkipsDependencyDirsByDefault(t *testing.T) {
	depFiles := map[string]string{
		"main.go":                       "package main\n",
		"node_modules/pkg/index.js":     "console.log(1)\n",
		"apps/web/node_modules/a/b.ts":  "export const x = 1\n",
		".venv/lib/site.py":             "x = 1\n",
		"services/api/.venv/lib/mod.py": "y = 2\n",
		"venv/lib/helper.py":            "z = 3\n",
	}

	for _, inGit := range []bool{false, true} {
		name := "plain dir"
		if inGit {
			name = "git repo without gitignore"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, depFiles)
			if inGit {
				git(t, dir, "init", "-q")
			}

			got := runLoc(t, dir)
			if !regexp.MustCompile(`Total\s+100\.0%\s+1\s+1\s+1\s`).MatchString(got) {
				t.Errorf("default run should count only main.go:\n%s", got)
			}
			wantIgnore := "Ignore   not a git repo — only hidden, node_modules and (.)venv skipped"
			if inGit {
				wantIgnore = "Ignore   .gitignore not found — only node_modules and (.)venv skipped"
			}
			if !strings.Contains(got, wantIgnore) {
				t.Errorf("missing ignore note %q:\n%s", wantIgnore, got)
			}

			all := runLoc(t, "-a", dir)
			if !regexp.MustCompile(`Total\s+100\.0%\s+6\s+6\s+6\s`).MatchString(all) {
				t.Errorf("-a should count all 6 files including node_modules/.venv/venv:\n%s", all)
			}
			if !strings.Contains(all, "Ignore   off (-a, counting all files)") {
				t.Errorf("missing -a ignore note:\n%s", all)
			}
		})
	}
}

func TestRunSubdirFindsParentGitignore(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		".gitignore":      "node_modules/\n",
		"apps/api/app.go": "package api\n",
	})
	git(t, dir, "init", "-q")

	got := runLoc(t, filepath.Join(dir, "apps", "api"))
	if !strings.Contains(got, "Ignore   .gitignore found") {
		t.Errorf("subdir inside repo with root .gitignore should report .gitignore found:\n%s", got)
	}
}

func TestRunSingleFileOmitsIgnoreNote(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"main.go": "package main\n"})

	got := runLoc(t, filepath.Join(dir, "main.go"))
	if strings.Contains(got, "Ignore") || strings.Contains(got, ".gitignore") {
		t.Errorf("single file target should not show ignore status:\n%s", got)
	}
}

func TestRunDeletedTrackedGitignoreReportsNotFound(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		".gitignore": "dist/\n",
		"main.go":    "package main\n",
	})
	git(t, dir, "init", "-q")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "init")
	if err := os.Remove(filepath.Join(dir, ".gitignore")); err != nil {
		t.Fatal(err)
	}

	got := runLoc(t, dir)
	if !strings.Contains(got, "Ignore   .gitignore not found — only node_modules and (.)venv skipped") {
		t.Errorf("deleting a tracked .gitignore from disk should report not found:\n%s", got)
	}
}

func TestRunRejectsDashPrefixedRemoteTarget(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"--", "--upload-pack=evil:repo.git"}, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "no such file or directory") {
		t.Errorf("expected missing-path error without invoking git clone, got %v", err)
	}
	if stderr.Len() != 0 {
		t.Errorf("expected no clone progress on stderr, got %q", stderr.String())
	}
}

func TestRunFromRepoSubfolderRespectsRootGitignoreAndAttributes(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		".gitignore":         "ignored/\n",
		".gitattributes":     "sub/gen.go linguist-generated\n",
		"sub/main.go":        "package sub\n",
		"sub/ignored/big.go": "package big\nvar x = 1\n",
		"sub/gen.go":         "package sub\n",
	})
	git(t, dir, "init", "-q")
	t.Chdir(filepath.Join(dir, "sub"))

	got := runLoc(t)
	if !regexp.MustCompile(`Total\s+100\.0%\s+1\s+1\s+1\s`).MatchString(got) {
		t.Errorf("expected only main.go to be counted from repo subfolder:\n%s", got)
	}
	if !strings.Contains(got, "Ignore   .gitignore found") {
		t.Errorf("expected .gitignore found from repo subfolder:\n%s", got)
	}
	if !strings.Contains(got, "Skipped  1 generated file (-g)") {
		t.Errorf("expected root .gitattributes to skip sub/gen.go:\n%s", got)
	}

	single := runLoc(t, "gen.go")
	if !strings.Contains(single, "Skipped  1 generated file (-g)") {
		t.Errorf("expected single relative file in subfolder to respect root .gitattributes:\n%s", single)
	}
}
