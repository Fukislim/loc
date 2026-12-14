# loc

![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)

Count lines of code, comments and blanks per language — fast, local and offline, with GitHub-style language colors.

![loc counting the fzf repository: a stacked language bar in GitHub colors above a table of languages with their share, files, lines, code, comments and blanks](docs/loc.png)

Run it in any folder to count what is on disk right now: committed, uncommitted and untracked files alike, nothing needs to be pushed. Point it at a GitHub repo, optionally with `@branch` or `@tag`, and it makes a shallow clone into a temporary folder (and says so on stderr), counts it, and removes the clone.

- **Share and a language bar** like GitHub's: each language's part of all code, in GitHub's language colors (dark ones lightened so they stay readable on dark terminals).
- **Counts code, not noise**: generated files, lockfiles, minified bundles and data or docs languages are left out by default, and a note says what was skipped.
- **Tests**: Code and Tests split each language's code into code outside and inside test files, so Code, Comments, Blanks and Tests add up to Lines.
- **Per folder, largest files and complexity** on request, plus **JSON** for scripts and agents.
- **An interactive mode** (`-t`, `--tui`) for digging in, while plain `loc` stays a quick check.
- **Fast**: the Go standard library (8,000 files, 3 million lines) takes about 0.3 seconds on an Apple Silicon Mac; a project with 58,000 files including `node_modules` and a virtualenv (`loc -a`) takes 1.5 seconds.

## Usage

```sh
loc                                  # the current folder
loc ~/projects/app                   # another folder
loc main.go                          # a single file
loc junegunn/fzf                     # a public GitHub repo
loc junegunn/fzf@0.40.0              # a branch or tag, also for any git URL
loc git@github.com:owner/repo.git    # any git URL, including SSH host aliases
loc -a                               # everything on disk, ignoring .gitignore
loc -g -d                            # include generated files and JSON/YAML/Markdown
loc -x evals,'*.sql'                 # leave out the evals folder and all SQL files
loc --dirs=2 --top=5                 # per folder, two levels deep, and the 5 largest files
loc --sort=complexity                # the 10 most branch-heavy files
loc --json                           # machine-readable output
loc --tui                            # explore interactively
loc --help                           # all options, explained
```

Options can go before or after the target (`loc -a ~/projects/app` or `loc ~/projects/app -a`). `--dirs` and `--top` take an optional number written with `=`: `--top=5`, not `--top 5`.

The colored bar and dots only appear when output goes to a terminal. Piped to a file or another program, or with `NO_COLOR` set, `loc` prints the plain table, Share column included. Rows are sorted by share, which is code and tests together. A language with a very small share can get no bar cell at all, just like on GitHub; its percentage is still in the table.

### Per folder and largest files

`--dirs` adds a table per top-level folder with each folder's language mix; `--dirs=2` goes one level deeper, which shows each crate or package in a monorepo. Files in the root are grouped as `./`. `--top` lists the 10 largest files by lines of code, `--top=25` lists 25, each with its complexity.

![loc junegunn/fzf --dirs --sort=complexity --top=5: the language table, a folder table with a small colored language-mix bar per folder, and the five most complex files](docs/dirs-top.png)

The folder table's last column shows a bar of the folder's language mix, its main language, that language's share of the folder, and how many other languages it contains.

### Complexity

Every file gets a complexity score: the number of branch points on its code lines (`if`, `for`, `while`, `case`, `catch`, `&&`, `||`, plus language-specific ones such as Python's `elif`, Ruby's `unless` and Rust's match arms `=>`). Like [`scc`](https://github.com/boyter/scc)'s estimate it approximates cyclomatic complexity without parsing, so compare files within one language rather than across languages. Comments never count; keywords inside strings do.

`--sort=complexity` orders `--top` by it, which surfaces refactoring candidates (`--sort` alone implies `--top`):

```
$ loc junegunn/fzf --sort=complexity --top=4
...
File               Language     Lines      Code  Comments    Blanks  Complexity
───────────────────────────────────────────────────────────────────────────────
src/terminal.go    Go           9,087     7,827       691       569       2,030
src/options.go     Go           4,036     3,764        68       204       1,208
test/test_core.rb  Ruby         3,212     2,715       176       321         715
src/tui/light.go   Go           2,053     1,711       194       148         487
───────────────────────────────────────────────────────────────────────────────
```

### Interactive mode

`loc --tui [target]` (or `-t`) opens a full-screen explorer for the same counts: browse folders like a file manager, filter and sort files, and change what is counted while you look. The other options (`-a`, `-g`, `-d`, `-x`) set its starting state.

![loc --tui junegunn/fzf in the Folders view: folders and files with share, lines, code, complexity and a language-mix bar, the selected row highlighted](docs/tui.png)

| Key | Action |
| --- | --- |
| `1` `2` `3`, `tab` | Languages, Folders, Files |
| `↑` `↓` `j` `k`, `pgup` `pgdn`, `home` `end` | Move |
| `enter` `→` | Languages: show that language's files · Folders: open the folder |
| `⌫` `←` `esc` | Folders: up one level · Files: clear the language and text filter |
| `s` | Sort by code, lines, complexity or name |
| `/` | Filter files by path while you type |
| `a` `g` `d` | Toggle ignored files (recounts), generated files, data and docs languages |
| `x` | Edit the exclude patterns |
| `?` / `q` | Help / quit |

Toggling `g`, `d` and `x` is instant because every counted file stays in memory; `a` recounts in the background. In narrow terminals the least useful columns drop away first (Blanks, Comments, Lines, Tests, Files), so Code, Share and Complexity stay visible. Once Tests is gone, Code shows all code, tests included. With a remote target the clone lives until you quit.

### JSON for scripts and agents

`-j` / `--json` prints the same data as JSON. Shares are percentages with one decimal; `folders` and `largest_files` appear only with `--dirs` and `--top`; `skipped` says what the defaults left out; `test_code` on languages and folders is their code in test files.

```sh
$ loc --json | jq -c '{main: .languages[0].name, share: .languages[0].share, tests: .tests.share}'
{"main":"Go","share":98.2,"tests":37.1}

$ loc junegunn/fzf -j --top=3 | jq -c '.largest_files[] | [.path, .code]'
["src/terminal.go",7827]
["src/options.go",3764]
["test/test_core.rb",2715]
```

```
$ loc . --json --dirs --top=1
{
  "target": ".",
  "languages": [
    { "name": "Go", "share": 98.2, "files": 28, "lines": 4663, "code": 4261, "comments": 13, "blanks": 389, "complexity": 899, "test_code": 1609 },
    { "name": "Shell", "share": 1.1, "files": 1, "lines": 51, "code": 46, "comments": 1, "blanks": 4, "complexity": 10, "test_code": 0 },
    { "name": "Makefile", "share": 0.8, "files": 1, "lines": 47, "code": 34, "comments": 0, "blanks": 13, "complexity": 0, "test_code": 0 }
  ],
  "total": { "files": 30, "lines": 4761, "code": 4341, "comments": 14, "blanks": 406, "complexity": 909 },
  "tests": { "share": 37.1, "files": 12, "lines": 1759, "code": 1609, "comments": 5, "blanks": 145, "complexity": 315 },
  "skipped": { "generated_files": 0, "data_files": 3, "excluded_files": 0 },
  "folders": [
    { "path": "./", "share": 98.9, "files": 29, "lines": 4710, "code": 4295, "comments": 13, "blanks": 402, "complexity": 899, "test_code": 1609, "languages": [{ "name": "Go", "share": 99.2, "code": 4261 }, { "name": "Makefile", "share": 0.8, "code": 34 }] },
    { "path": "docs/", "share": 1.1, "files": 1, "lines": 51, "code": 46, "comments": 1, "blanks": 4, "complexity": 10, "test_code": 0, "languages": [{ "name": "Shell", "share": 100, "code": 46 }] }
  ],
  "largest_files": [
    { "path": "main_test.go", "language": "Go", "lines": 638, "code": 569, "comments": 2, "blanks": 67, "complexity": 101 }
  ]
}
```

## What gets counted

- **Inside a git repo**, the file list comes from `git ls-files --cached --others --exclude-standard`: tracked files plus untracked files that `.gitignore` does not exclude. Files deleted from disk but still tracked are skipped.
- **Outside a git repo**, or in a folder that its enclosing repo ignores (such as Homebrew's `Cellar`), every file is walked except hidden files and folders.
- **Dependency folders (`node_modules`, `.venv`, `venv`) are skipped by default** even if they are not in `.gitignore` or you run outside a git repo.
- **Ignore status is always shown**: the notes below the table confirm `.gitignore found` in a normal repo, `off (-a, counting all files)` with `-a`, or highlight a red warning bar when no `.gitignore` is found or the target is outside git.
- **With `-a` / `--all`**, every file on disk is walked: `.gitignore` is ignored and hidden files and folders are included, so `node_modules/`, `.venv/`, `target/` and other build output count too. Only the `.git` folder itself is skipped. The result is always a superset of the default.
- **Generated files are skipped** unless you pass `-g` / `--generated`. A file counts as generated when it is a lockfile (`package-lock.json`, `pnpm-lock.yaml`, …), minified (`*.min.js`, `*.min.css`, or any code file whose lines average more than 255 characters, as `scc` does; Markdown and TeX are exempt because one-line paragraphs are normal there), has `Code generated`, `DO NOT EDIT`, `@generated` or `auto-generated` in its first five lines, or is marked `linguist-generated` or `linguist-vendored` in `.gitattributes`, the same markers GitHub's language bar respects. Folders like `vendor/` are not skipped by name; mark them in `.gitattributes` if they should not count.
- **Data and docs languages are skipped** unless you pass `-d` / `--data`: JSON, YAML, TOML, XML and Markdown. Like GitHub's language bar, the default shows programming and markup languages only, so shares reflect code.
- **Excluded with `-x` / `--exclude`**: comma-separated patterns, or repeat `-x`. A plain name or glob matches any file or folder name at any depth (`evals`, `*.sql`, `test*`); a pattern with a `/` matches a path from the root (`crates/app-tui`, `crates/*/tests`).
- Only files with a recognised language are counted, by extension or by name (`Makefile`, `Dockerfile`, `CMakeLists.txt`, …). Binary files, files you can't read, symlinks inside the target and submodules are skipped. See [`languages.go`](languages.go) for the list.

The **Skipped** note under the table counts generated, data and docs, and excluded files, so a pattern that matches nothing is easy to spot.

### Tests

The **Tests** column shows how many code lines of each language or folder are in test files; the **Code** column shows the rest. Comments and blanks in test files stay under Comments and Blanks, so Code, Comments, Blanks and Tests add up to Lines. The percentage after Tests is the part of that row's code (Code plus Tests) that is test code: `1,276 (39%)` means 39% of that language's code is tests. Share, the language bar and `--sort=code` use Code plus Tests, like GitHub. In `--json`, `code` is still all code and `test_code` is the part in test files. A file is a test file when it sits in a folder named `test`, `tests`, `__tests__`, `spec`, `specs`, `testdata` or `e2e`, or when its name follows a common convention: `*_test.go`, `test_*.py`, `conftest.py`, `*.test.ts`, `*.spec.js`, `*_spec.rb`, `FooTest.java`, `FooTests.swift`, and similar. Tests inside regular source files, such as Rust's `#[cfg(test)] mod tests`, count as regular code.

### How lines are classified

| Kind     | Rule                                                                 |
| -------- | -------------------------------------------------------------------- |
| Blank    | Only whitespace                                                       |
| Comment  | Starts with a line comment, or lies inside a block comment            |
| Code     | Everything else, including code with a trailing comment               |

A block comment only opens when it starts a line, so `"/api/*"` in a string never swallows the lines below it. The trade-off: a block comment opened after code on the same line is counted as code. Python docstrings count as code.

## Install

Requires Go 1.26+ and `git`.

```sh
go install github.com/Fukislim/loc@latest
```

Or build from a local checkout:

```sh
make install
```

Both put `loc` in `$(go env GOBIN)` (or `$(go env GOPATH)/bin`); make sure that folder is on your `PATH`. Remove it again with `make uninstall`.

## Options

| Option | Effect |
| --- | --- |
| `-a`, `--all` | Count every file on disk: ignore `.gitignore`, include hidden files and folders |
| `-g`, `--generated` | Count generated and vendored files, lockfiles and minified code too |
| `-d`, `--data` | Count JSON, YAML, TOML, XML and Markdown too |
| `-x`, `--exclude PATTERNS` | Leave out files and folders by name, glob or path |
| `--dirs[=N]` | Add a table per folder, N levels deep (default 1) |
| `--top[=N]` | Add the N largest files with their complexity (default 10) |
| `--sort=KEY` | Order `--top` by `code` (default), `lines` or `complexity` |
| `-t`, `--tui` | Explore interactively |
| `-j`, `--json` | Print JSON instead of tables |
| `-h`, `--help` | Show all options with explanations and examples |

Set [`NO_COLOR`](https://no-color.org) to turn colors off. Colors need a terminal with 24-bit color support (iTerm2, Ghostty, WezTerm, kitty, recent Terminal.app). Remote clones run with `GIT_TERMINAL_PROMPT=0`, so a missing or private repo fails fast instead of asking for a password; use an SSH URL for private repos.

## Development

| Command                       | What it does                                   |
| ----------------------------- | ---------------------------------------------- |
| `make`                        | List targets                                   |
| `make check`                  | Compile, `go vet` and run tests                 |
| `make run ARGS=junegunn/fzf`  | Run from source                                |
| `make build`                  | Build `./loc`                                  |
| `make install` / `uninstall`  | Install into or remove from `GOBIN`            |
| `make screenshots`            | Regenerate the images in `docs/`               |
| `make clean`                  | Remove `./loc`                                 |

The end-to-end tests build real git repos in temporary folders, including a `file://` clone, so they run offline. The TUI tests drive the model with key presses and check that every view fits the window.

`make screenshots` runs the installed `loc` inside [tmux](https://github.com/tmux/tmux), captures the colored output and renders it with [freeze](https://github.com/charmbracelet/freeze) (`go install github.com/charmbracelet/freeze@latest`). It uses Hack Nerd Font Mono; point `FONT` at another monospace `.ttf` to change that. Run `make install` first so the images show the current code.
