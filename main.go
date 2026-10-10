package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

const usage = `Usage: loc [-a] [target]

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

func run(args []string, stdout, stderr io.Writer) error {
	target, all, err := parseArgs(args, stderr)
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
	root, paths, err := listFiles(dir, all)
	if err != nil {
		return err
	}
	files, err := countFiles(root, paths)
	if err != nil {
		return err
	}
	return render(stdout, summarize(files), isTerminal(stdout) && os.Getenv("NO_COLOR") == "")
}

func parseArgs(args []string, stderr io.Writer) (target string, all bool, err error) {
	flags := flag.NewFlagSet("loc", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprint(stderr, usage) }
	flags.BoolVar(&all, "a", false, "")
	flags.BoolVar(&all, "all", false, "")

	var targets []string
	for {
		if err := flags.Parse(args); err != nil {
			return "", false, err
		}
		if flags.NArg() == 0 {
			break
		}
		targets = append(targets, flags.Arg(0))
		args = flags.Args()[1:]
	}
	switch len(targets) {
	case 0:
		return ".", all, nil
	case 1:
		return targets[0], all, nil
	}
	flags.Usage()
	return "", false, errors.New("expected at most one target")
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
