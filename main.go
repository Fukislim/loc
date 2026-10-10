package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
)

const usage = `Usage: loc [-a] [-g] [-d] [--dirs[=N]] [target]

Count lines of code, comments and blanks per language.

target is one of:
  a directory or file    loc ~/projects/app   (default: .)
  a GitHub repo          loc junegunn/fzf
  any git URL            loc git@github.com:owner/repo.git

Inside a git repo, files excluded by .gitignore are skipped.
Outside a git repo, hidden files and folders are skipped.

Options:
  -a, --all    count every file on disk: ignore .gitignore and include
               hidden files and folders (only .git itself is skipped)
  -g, --generated
               also count generated and vendored files: lockfiles,
               minified code, files whose header says "Code generated",
               "DO NOT EDIT" or "@generated", and files marked
               linguist-generated or linguist-vendored in .gitattributes
  -d, --data   also count data and docs languages: JSON, YAML, TOML,
               XML and Markdown (left out by default, like on GitHub)
  --dirs[=N]   add a table per folder, N levels deep (default 1), with
               each folder's main language and language mix
  -h, --help   show this help

In a terminal, a colored bar shows each language's share.
Set NO_COLOR=1 to turn colors off.
`

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "loc:", err)
		os.Exit(1)
	}
}

type options struct {
	all       bool
	generated bool
	data      bool
	dirs      int
}

type levelFlag struct {
	value    *int
	fallback int
}

func (f levelFlag) IsBoolFlag() bool { return true }

func (f levelFlag) String() string {
	if f.value == nil {
		return ""
	}
	return strconv.Itoa(*f.value)
}

func (f levelFlag) Set(text string) error {
	if text == "true" {
		*f.value = f.fallback
		return nil
	}
	n, err := strconv.Atoi(text)
	if err != nil || n < 1 {
		return fmt.Errorf("want a positive number, got %q", text)
	}
	*f.value = n
	return nil
}

func run(args []string, stdout, stderr io.Writer) error {
	target, opts, err := parseArgs(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}
	dir, cleanup, err := resolve(target)
	defer cleanup()
	if err != nil {
		return err
	}
	root, paths, err := listFiles(dir, opts.all)
	if err != nil {
		return err
	}
	files, err := countFiles(root, paths)
	if err != nil {
		return err
	}
	if !opts.generated {
		markLinguistGenerated(files, linguistMarked(root, paths))
	}
	return render(stdout, summarize(files, opts), isTerminal(stdout) && os.Getenv("NO_COLOR") == "")
}

func markLinguistGenerated(files []fileCount, marked map[string]bool) {
	for i := range files {
		if marked[files[i].path] {
			files[i].generated = true
		}
	}
}

func parseArgs(args []string, stderr io.Writer) (target string, opts options, err error) {
	flags := flag.NewFlagSet("loc", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprint(stderr, usage) }
	for _, name := range []string{"a", "all"} {
		flags.BoolVar(&opts.all, name, false, "")
	}
	for _, name := range []string{"g", "generated"} {
		flags.BoolVar(&opts.generated, name, false, "")
	}
	for _, name := range []string{"d", "data"} {
		flags.BoolVar(&opts.data, name, false, "")
	}
	flags.Var(levelFlag{&opts.dirs, 1}, "dirs", "")

	var targets []string
	for {
		if err := flags.Parse(args); err != nil {
			return "", options{}, err
		}
		if flags.NArg() == 0 {
			break
		}
		targets = append(targets, flags.Arg(0))
		args = flags.Args()[1:]
	}
	switch len(targets) {
	case 0:
		return ".", opts, nil
	case 1:
		return targets[0], opts, nil
	}
	flags.Usage()
	return "", options{}, errors.New("expected at most one target")
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
