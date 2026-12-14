package main

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"syscall"
)

const usage = `loc counts lines of code, comments and blanks per language.

Usage:
  loc [options] [target]

Target (default: the current folder):
  ~/projects/app                  a folder, counted offline as it is on disk
  main.go                         a single file
  junegunn/fzf                    a GitHub repo, cloned to a temporary folder
  junegunn/fzf@0.40.0             a branch or tag of a repo (any URL works too)
  git@github.com:owner/repo.git   any git URL, including SSH host aliases

Options:
  -a, --all         Count every file on disk: ignore .gitignore and include
                    hidden files and folders. Only .git itself is skipped.
  -g, --generated   Count generated and vendored files too: lockfiles,
                    minified code (*.min.js, or lines averaging over 255
                    characters), files whose first lines say "Code
                    generated", "DO NOT EDIT" or "@generated", and files
                    marked linguist-generated or linguist-vendored in
                    .gitattributes.
  -d, --data        Count data and docs languages too: JSON, YAML, TOML,
                    XML and Markdown. Left out by default, like on GitHub.
  -x, --exclude PATTERNS
                    Leave out files and folders. Comma-separated, or repeat
                    -x. A name matches at any depth (evals, *.sql); a path
                    matches from the root (crates/app-tui, crates/*/tests).
      --dirs[=N]    Add a table per folder, N levels deep (default 1), with
                    each folder's main language and language mix.
      --top[=N]     Add the N largest files by lines of code (default 10),
                    with each file's complexity: a count of branch points
                    such as if, for, while, case, && and ||.
      --sort=KEY    Order --top by code (default), lines or complexity.
                    --sort=complexity finds refactoring candidates.
  -t, --tui         Explore interactively: browse folders, filter and sort
                    files, and toggle -a, -g, -d and -x live. Press ? inside
                    for the keys.
  -j, --json        Print JSON instead of tables, for scripts and agents.
                    Shares are percentages; folders and largest_files
                    appear with --dirs and --top.
  -h, --help        Show this help.

Options can go before or after the target. --dirs and --top take an
optional number, written with =: --top=5.

What is counted:
  In a git repo: tracked files plus untracked files that .gitignore does
  not exclude, so uncommitted work counts. Outside a git repo: every file
  except hidden files and folders. node_modules, .venv and venv are skipped
  by default unless -a is passed.

Output:
  A table per language with its share of all code. Code and Tests split
  that code into code outside and inside test files, so Code, Comments,
  Blanks and Tests add up to Lines; the percentage after Tests is the part
  of all code that is test code. A note says what was skipped. In a
  terminal a colored bar shows the language mix. Colors are off when the
  output is piped or NO_COLOR is set.

Examples:
  loc                       this folder
  loc -a ~/projects/app     include node_modules, .venv and other ignored files
  loc --dirs=2 --top=5      which folders and files are biggest
  loc --sort=complexity     the 10 most branch-heavy files
  loc -t ~/projects/app     browse a project interactively
  loc -x evals,'*.sql'      leave out the evals folder and SQL files
  loc junegunn/fzf -d       a GitHub repo, including Markdown and config files
  loc --json | jq '.languages[0].name'    the main language, for scripts
`

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "loc:", err)
		os.Exit(1)
	}
}

const defaultTop = 10

type options struct {
	all       bool
	generated bool
	data      bool
	dirs      int
	top       int
	json      bool
	exclude   []string
	sort      string
	tui       bool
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
	if opts.tui {
		return runTUI(target, opts, stdout)
	}
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(interrupts)
	dir, cleanup, err := resolve(target, stderr)
	defer cleanup()
	if err != nil {
		return err
	}
	go func() {
		<-interrupts
		cleanup()
		os.Exit(130)
	}()
	files, mode, err := collectWith(dir, opts.all, opts.exclude, opts.top > 0 || opts.json, !opts.generated)
	if err != nil {
		return err
	}
	s := summarize(files, opts)
	s.ignore = mode
	if opts.json {
		return renderJSON(stdout, target, s)
	}
	return render(stdout, s, isTerminal(stdout) && os.Getenv("NO_COLOR") == "" && enableColors(stdout))
}

func collect(dir string, all bool, exclude []string) ([]fileCount, ignoreMode, error) {
	return collectWith(dir, all, exclude, true, true)
}

func collectWith(dir string, all bool, exclude []string, needComplexity, needGenerated bool) ([]fileCount, ignoreMode, error) {
	list, err := listFiles(dir, all)
	if err != nil {
		return nil, ignoreNone, err
	}
	var marked chan map[string]bool
	if list.inGit && needGenerated {
		marked = make(chan map[string]bool, 1)
		go func() { marked <- linguistMarked(list.root, list.paths) }()
	}
	files, err := countFiles(list, exclude, needComplexity, needGenerated)
	if err != nil {
		return nil, ignoreNone, err
	}
	if marked != nil {
		markLinguistGenerated(files, <-marked)
	}
	return files, list.mode, nil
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
	flags.Var(levelFlag{&opts.top, defaultTop}, "top", "")
	flags.StringVar(&opts.sort, "sort", "", "")
	for _, name := range []string{"t", "tui"} {
		flags.BoolVar(&opts.tui, name, false, "")
	}
	for _, name := range []string{"x", "exclude"} {
		flags.Var(patternsFlag{&opts.exclude}, name, "")
	}
	for _, name := range []string{"j", "json"} {
		flags.BoolVar(&opts.json, name, false, "")
	}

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
	if opts.sort != "" && opts.top == 0 {
		opts.top = defaultTop
	}
	opts.sort = cmp.Or(opts.sort, "code")
	if _, ok := sortKeys[opts.sort]; !ok {
		return "", options{}, fmt.Errorf("--sort must be code, lines or complexity, got %q", opts.sort)
	}
	if opts.tui && opts.json {
		return "", options{}, errors.New("--tui and --json can't be combined")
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
