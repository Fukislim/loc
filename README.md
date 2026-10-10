# loc

![Go](https://img.shields.io/badge/Go-1.25%2B-00ADD8?logo=go&logoColor=white)

Count lines of code, comments and blanks per language — fast, local and offline.

Run it in any folder to count what is on disk right now: committed, uncommitted and untracked files alike, nothing needs to be pushed. Point it at a GitHub repo and it makes a shallow clone into a temporary folder, counts it, and removes the clone.

```
$ loc junegunn/fzf
Language       Files     Lines      Code  Comments    Blanks
────────────────────────────────────────────────────────────
Go                90    33,953    28,547     2,671     2,735
Ruby              12     8,608     7,281       464       863
Markdown           9     6,163     5,144         6     1,013
Vim script         1     1,321     1,073       117       131
Shell              6     1,188       893       185       110
YAML              14       595       498        21        76
Zsh                2       679       476       149        54
Fish               3       406       270        68        68
Makefile           1       232       174        16        42
PowerShell         1        65        60         0         5
Dockerfile         1        22        18         2         2
TOML               1        12        10         1         1
────────────────────────────────────────────────────────────
Total            141    53,244    44,444     3,700     5,100
```

The Go standard library (8,000 files, 3 million lines) takes about half a second on an Apple Silicon Mac.

## Usage

```sh
loc                                  # the current folder
loc ~/projects/app                     # another folder
loc main.go                          # a single file
loc junegunn/fzf                     # a public GitHub repo
loc git@github.com:owner/repo.git    # any git URL, including SSH host aliases
```

Rows are sorted by lines of code. Numbers use thousands separators.

## What gets counted

- **Inside a git repo**, the file list comes from `git ls-files --cached --others --exclude-standard`: tracked files plus untracked files that `.gitignore` does not exclude. Files deleted from disk but still tracked are skipped.
- **Outside a git repo**, or in a folder that its enclosing repo ignores (such as Homebrew's `Cellar`), every file is walked except hidden files and folders.
- Only files with a recognised language are counted, by extension or by name (`Makefile`, `Dockerfile`, `CMakeLists.txt`, …). Binary files, symlinks and submodules are skipped. See [`languages.go`](languages.go) for the list.

### How lines are classified

| Kind     | Rule                                                                 |
| -------- | -------------------------------------------------------------------- |
| Blank    | Only whitespace                                                       |
| Comment  | Starts with a line comment, or lies inside a block comment            |
| Code     | Everything else, including code with a trailing comment               |

A block comment only opens when it starts a line, so `"/api/*"` in a string never swallows the lines below it. The trade-off: a block comment opened after code on the same line is counted as code. Python docstrings count as code.

## Install

Requires Go 1.25+ and `git`.

```sh
make install
```

This puts `loc` in `$(go env GOBIN)` (or `$(go env GOPATH)/bin`); make sure that folder is on your `PATH`. Remove it again with `make uninstall`.

## Configuration

None. `loc` has no flags besides `-h`. Remote clones run with `GIT_TERMINAL_PROMPT=0`, so a missing or private repo fails fast instead of asking for a password; use an SSH URL for private repos.

## Development

| Command                       | What it does                          |
| ----------------------------- | ------------------------------------- |
| `make`                        | List targets                          |
| `make check`                  | Compile, `go vet` and run tests        |
| `make run ARGS=junegunn/fzf`  | Run from source                       |
| `make build`                  | Build `./loc`                         |
| `make install` / `uninstall`  | Install into or remove from `GOBIN`   |
| `make clean`                  | Remove `./loc`                        |

The end-to-end tests build real git repos in temporary folders, including a `file://` clone, so they run offline.
