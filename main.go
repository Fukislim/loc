package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

const usage = `Usage: loc [target]

Count lines of code, comments and blanks per language.

target is one of:
  a directory or file    loc ~/projects/app   (default: .)
  a GitHub repo          loc junegunn/fzf
  any git URL            loc git@github.com:owner/repo.git
`

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "loc:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("loc", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprint(stderr, usage) }
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() > 1 {
		flags.Usage()
		return errors.New("expected at most one target")
	}

	target := "."
	if flags.NArg() == 1 {
		target = flags.Arg(0)
	}
	dir, cleanup, err := resolve(target)
	defer cleanup()
	if err != nil {
		return err
	}
	paths, err := listFiles(dir)
	if err != nil {
		return err
	}
	byLanguage, err := countFiles(paths)
	if err != nil {
		return err
	}
	return render(stdout, byLanguage, isTerminal(stdout) && os.Getenv("NO_COLOR") == "")
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
