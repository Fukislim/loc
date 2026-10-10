# loc

![Go](https://img.shields.io/badge/Go-1.25%2B-00ADD8?logo=go&logoColor=white)

Count lines of code, comments and blanks per language — fast, local and offline.

Run it in any folder to count what is on disk right now: committed, uncommitted and untracked files alike, nothing needs to be pushed. Point it at a GitHub repo and it makes a shallow clone into a temporary folder, counts it, and removes the clone.

```
$ loc junegunn/fzf
██████████████████████████████████████████████████████████████████████

  Language     Share     Files     Lines      Code  Comments    Blanks
──────────────────────────────────────────────────────────────────────
● Go           64.2%        90    33,953    28,547     2,671     2,735
● Ruby         16.4%        12     8,608     7,281       464       863
● Markdown     11.6%         9     6,163     5,144         6     1,013
● Vim script    2.4%         1     1,321     1,073       117       131
● Shell         2.0%         6     1,188       893       185       110
● YAML          1.1%        14       595       498        21        76
● Zsh           1.1%         2       679       476       149        54
● Fish          0.6%         3       406       270        68        68
● Makefile      0.4%         1       232       174        16        42
● PowerShell    0.1%         1        65        60         0         5
● Dockerfile    0.0%         1        22        18         2         2
● TOML          0.0%         1        12        10         1         1
──────────────────────────────────────────────────────────────────────
  Total       100.0%       141    53,244    44,444     3,700     5,100
```

In a terminal the bar on top is a stacked chart in GitHub's language colors, like the language bar on a GitHub repo page; each `●` shows the matching color. **Share** is each language's part of all lines of code.

The Go standard library (8,000 files, 3 million lines) takes about half a second on an Apple Silicon Mac.

## Usage

```sh
loc                                  # the current folder
loc ~/projects/app                     # another folder
loc main.go                          # a single file
loc junegunn/fzf                     # a public GitHub repo
loc git@github.com:owner/repo.git    # any git URL, including SSH host aliases
loc -a                               # everything on disk, ignoring .gitignore
loc --help                           # usage
```

Flags may come before or after the target (`loc -a ~/projects/app` or `loc ~/projects/app -a`).

Rows are sorted by lines of code. Numbers use thousands separators.

The colored bar and dots only appear when output goes to a terminal. When piped to a file or another program, or when `NO_COLOR` is set, `loc` prints the plain table with the Share column. A language with a very small share can get no bar cell at all, just like on GitHub; its percentage is still in the table.

### Per folder

`--dirs` adds a table per top-level folder; `--dirs=2` goes one level deeper, which shows each crate or package in a monorepo. Files in the root are grouped as `./`.

```
$ loc ~/projects/app --dirs=2
...
Folder                     Share     Files     Lines      Code  Comments    Blanks  Languages
───────────────────────────────────────────────────────────────────────────────────────────────────
crates/app-core/          12.2%        30    10,000     9,403         0       597  Rust 100.0%
packs/app-pack-demo/   11.8%        35     9,671     9,092         0       579  Rust 100.0%
crates/app-cli/           11.6%        48     9,470     8,886       167       417  Rust 100.0%
evals/tb/                   5.6%        57     5,538     4,299       263       976  Python 79.0% +1
```

The last column shows the folder's main language, its share of that folder, and how many other languages it contains. In a terminal a small colored bar in front shows the full language mix.

### Largest files

`--top` lists the 10 largest files by lines of code; `--top=25` lists 25. Combine it with `--dirs` to see where the code lives:

```
$ loc ~/projects/app --top=3
...
File                                     Language     Lines      Code  Comments    Blanks
─────────────────────────────────────────────────────────────────────────────────────────
packs/app-pack-demo/src/tools.rs     Rust         1,227     1,159         0        68
crates/app-core/tests/it/agent_loop.rs  Rust         1,143     1,074         0        69
crates/app-core/src/agent.rs            Rust         1,065     1,014         0        51
─────────────────────────────────────────────────────────────────────────────────────────
```

Values need `=`: write `--top=5`, not `--top 5`.

## What gets counted

- **Inside a git repo**, the file list comes from `git ls-files --cached --others --exclude-standard`: tracked files plus untracked files that `.gitignore` does not exclude. Files deleted from disk but still tracked are skipped.
- **Outside a git repo**, or in a folder that its enclosing repo ignores (such as Homebrew's `Cellar`), every file is walked except hidden files and folders.
- **With `-a` / `--all`**, every file on disk is walked: `.gitignore` is ignored and hidden files and folders are included, so `node_modules/`, `.venv/`, `target/` and other build output count too. Only the `.git` folder itself is skipped. The result is always a superset of the default.
- **Generated files are skipped** unless you pass `-g` / `--generated`, and a note under the table says how many. A file counts as generated when it is a lockfile (`package-lock.json`, `pnpm-lock.yaml`, …), minified (`*.min.js`, `*.min.css`), has `Code generated`, `DO NOT EDIT`, `@generated` or `auto-generated` in its first five lines, or is marked `linguist-generated` or `linguist-vendored` in `.gitattributes`, the same markers GitHub's language bar respects. Folders like `vendor/` are not skipped by name; mark them in `.gitattributes` if they should not count.
- **Data and docs languages are skipped** unless you pass `-d` / `--data`: JSON, YAML, TOML, XML and Markdown. Like GitHub's language bar, the default shows programming and markup languages only, so shares reflect code. The note under the table says how many files were left out.
- Only files with a recognised language are counted, by extension or by name (`Makefile`, `Dockerfile`, `CMakeLists.txt`, …). Binary files, symlinks and submodules are skipped. See [`languages.go`](languages.go) for the list.

### Tests

The `Tests` line under the table shows how much of the counted code lives in test files. A file is a test file when it sits in a folder named `test`, `tests`, `__tests__`, `spec`, `specs`, `testdata` or `e2e`, or when its name follows a common convention: `*_test.go`, `test_*.py`, `conftest.py`, `*.test.ts`, `*.spec.js`, `*_spec.rb`, `FooTest.java`, `FooTests.swift`, and similar. Tests inside regular source files, such as Rust's `#[cfg(test)] mod tests`, count as regular code.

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

Flags: `-a` (count ignored and hidden files), `-g` (count generated files), `-d` (count data and docs languages), `--dirs[=N]`, `--top[=N]`, `-h`. Run `loc --help` for the full description. Set [`NO_COLOR`](https://no-color.org) to turn off the colored bar. Colors need a terminal with 24-bit color support (iTerm2, Ghostty, WezTerm, kitty, recent Terminal.app). Remote clones run with `GIT_TERMINAL_PROMPT=0`, so a missing or private repo fails fast instead of asking for a password; use an SSH URL for private repos.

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
