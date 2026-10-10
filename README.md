# loc

![Go](https://img.shields.io/badge/Go-1.25%2B-00ADD8?logo=go&logoColor=white)

Count lines of code, comments and blanks per language — fast, local and offline.

Run it in any folder to count what is on disk right now: committed, uncommitted and untracked files alike, nothing needs to be pushed. Point it at a GitHub repo, optionally with `@branch` or `@tag`, and it makes a shallow clone into a temporary folder, counts it, and removes the clone.

```
$ loc junegunn/fzf
██████████████████████████████████████████████████████████████████████

  Language     Share     Files     Lines      Code  Comments    Blanks
──────────────────────────────────────────────────────────────────────
● Go           73.3%        88    33,573    28,185     2,665     2,723
● Ruby         18.9%        12     8,608     7,281       464       863
● Vim script    2.8%         1     1,321     1,073       117       131
● Shell         2.3%         6     1,188       893       185       110
● Zsh           1.2%         2       679       476       149        54
● Fish          0.7%         3       406       270        68        68
● Makefile      0.5%         1       232       174        16        42
● PowerShell    0.2%         1        65        60         0         5
● Dockerfile    0.0%         1        22        18         2         2
──────────────────────────────────────────────────────────────────────
  Total       100.0%       115    46,094    38,430     3,666     3,998

Tests    43 files · 12,678 lines of code · 33.0% of all code
Skipped  2 generated files (-g) · 24 data and docs files (-d)
```

In a terminal the bar on top is a stacked chart in GitHub's language colors, like the language bar on a GitHub repo page; each `●` shows the matching color. **Share** is each language's part of all lines of code. Under the table, **Tests** shows how much code lives in test files and **Skipped** what the defaults left out.

The Go standard library (8,000 files, 3 million lines) takes about 0.3 seconds on an Apple Silicon Mac; a project with 58,000 files including `node_modules` and a virtualenv (`loc -a`) takes 1.5 seconds.

## Usage

```sh
loc                                  # the current folder
loc ~/projects/app                     # another folder
loc main.go                          # a single file
loc junegunn/fzf                     # a public GitHub repo
loc junegunn/fzf@0.40.0              # a branch or tag, also for any git URL
loc git@github.com:owner/repo.git    # any git URL, including SSH host aliases
loc -a                               # everything on disk, ignoring .gitignore
loc -g -d                            # include generated files and JSON/YAML/Markdown
loc -x evals,'*.sql'                 # leave out the evals folder and all SQL files
loc --dirs=2 --top=5                 # per folder, two levels deep, and the 5 largest files
loc --json                           # machine-readable output
loc --tui                            # explore interactively
loc --help                           # all options, explained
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

### Complexity

Every file gets a complexity score: the number of branch points on its code lines (`if`, `for`, `while`, `case`, `catch`, `&&`, `||`, plus language-specific ones such as Python's `elif`, Ruby's `unless` and Rust's match arms `=>`). Like [`scc`](https://github.com/boyter/scc)'s estimate it approximates cyclomatic complexity without parsing, so compare files within one language rather than across languages. Comments never count; keywords inside strings do.

`--sort=complexity` orders `--top` by it, which surfaces refactoring candidates (`--sort` alone implies `--top`):

```
$ loc ~/projects/app --sort=complexity --top=4
...
File                                  Language     Lines      Code  Comments    Blanks  Complexity
──────────────────────────────────────────────────────────────────────────────────────────────────
crates/app-tui/src/app.rs            Rust           890       852         0        38         196
crates/app-core/src/agent.rs         Rust         1,065     1,014         0        51         163
crates/app-core/src/policy.rs        Rust           831       791         0        40         158
packs/app-pack-demo/src/tools.rs  Rust         1,227     1,159         0        68         143
──────────────────────────────────────────────────────────────────────────────────────────────────
```

JSON output includes `complexity` for every language, folder, file and the total.

### JSON for scripts and agents

`-j` / `--json` prints the same data as JSON. Shares are percentages with one decimal; `folders` and `largest_files` appear only with `--dirs` and `--top`; `skipped` says what the defaults left out.

```sh
$ loc ~/projects/mytool --json | jq -c '{main: .languages[0].name, share: .languages[0].share, tests: .tests.share}'
{"main":"Go","share":84.5,"tests":44.2}

$ loc junegunn/fzf -j --top=3 | jq -c '.largest_files[] | [.path, .code]'
["src/terminal.go",7641]
["src/options.go",3727]
["test/test_core.rb",2557]
```

```
$ loc ~/projects/mytool --json --dirs --top=1
{
  "target": "/home/user/projects/mytool",
  "languages": [
    { "name": "Go", "share": 84.5, "files": 2, "lines": 235, "code": 212, "comments": 0, "blanks": 23 },
    { "name": "Makefile", "share": 14.3, "files": 1, "lines": 47, "code": 36, "comments": 0, "blanks": 11 },
    { "name": "Shell", "share": 1.2, "files": 1, "lines": 16, "code": 3, "comments": 12, "blanks": 1 }
  ],
  "total": { "files": 4, "lines": 298, "code": 251, "comments": 12, "blanks": 35 },
  "tests": { "share": 44.2, "files": 1, "lines": 121, "code": 111, "comments": 0, "blanks": 10 },
  "skipped": { "generated_files": 0, "data_files": 1 },
  "folders": [
    { "path": "./", "share": 100, "files": 4, "lines": 298, "code": 251, "comments": 12, "blanks": 35, "languages": [{ "name": "Go", "share": 84.5, "code": 212 }, { "name": "Makefile", "share": 14.3, "code": 36 }, { "name": "Shell", "share": 1.2, "code": 3 }] }
  ],
  "largest_files": [
    { "path": "main_test.go", "language": "Go", "lines": 121, "code": 111, "comments": 0, "blanks": 10 }
  ]
}
```

### Interactive mode

`loc --tui [target]` opens a full-screen explorer for the same counts. Plain `loc` stays the quick check; the TUI is for digging in. Every other option (`-a`, `-g`, `-d`, `-x`) sets its starting state.

```
 loc  /home/user/projects/app                              426 files · 82,937 lines · 76,906 code
 ██████████████████████████████████████████████████████████████████████████████████████████████████

  1 Languages   2 Folders   3 Files    ./crates/                                         sort: code

   Name              Share     Files     Lines      Code  Complexity  Languages
 ──────────────────────────────────────────────────────────────────────────────────────────────────
 ▸ app-core/        12.2%        30    10,000     9,403         970  ██████████ Rust 100.0%
 ▸ app-cli/         11.6%        48     9,470     8,886         971  ██████████ Rust 100.0%
 ▸ app-providers/    6.7%        16     5,472     5,170         595  ██████████ Rust 100.0%
 ▸ app-tui/          4.3%         9     3,482     3,341         502  ██████████ Rust 100.0%
 ▸ app-sandbox/      4.1%        14     3,354     3,142         308  ██████████ Rust 100.0%
 ▸ app-server/       3.6%        10     2,953     2,778         254  ██████████ Rust 100.0%
 ▸ app-config/       3.5%         9     2,957     2,723         265  ██████████ Rust 100.0%
 ▸ app-web/          3.1%         9     2,513     2,360         230  ██████████ Rust 90.9% +2
 ▸ app-store/        2.9%        19     2,429     2,238          21  ██████████ Rust 89.3% +1
 ▸ app-delegate/     2.8%        14     2,284     2,185         223  ██████████ Rust 97.3% +1
 ▸ app-node/         2.7%         9     2,274     2,113         193  ██████████ Rust 100.0%
 ──────────────────────────────────────────────────────────────────────────────────────────────────
 Tests  145 files · 16,947 lines of code · 22.0% of all code   │   Skipped  282 data and docs files…
 a ignored files off   g generated off   d data & docs off   x exclude none
 ? help  q quit  ↑↓ move  enter open  ⌫ back  tab view  s sort  / filter  a g d x toggle
```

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

Toggling `g`, `d` and `x` is instant because every counted file stays in memory; `a` recounts in the background. Columns drop away in narrow terminals, least useful first (Blanks, Comments, Lines, Files), so Code, Share and Complexity stay visible. With a remote target the clone lives until you quit.

## What gets counted

- **Inside a git repo**, the file list comes from `git ls-files --cached --others --exclude-standard`: tracked files plus untracked files that `.gitignore` does not exclude. Files deleted from disk but still tracked are skipped.
- **Outside a git repo**, or in a folder that its enclosing repo ignores (such as Homebrew's `Cellar`), every file is walked except hidden files and folders.
- **With `-a` / `--all`**, every file on disk is walked: `.gitignore` is ignored and hidden files and folders are included, so `node_modules/`, `.venv/`, `target/` and other build output count too. Only the `.git` folder itself is skipped. The result is always a superset of the default.
- **Generated files are skipped** unless you pass `-g` / `--generated`, and a note under the table says how many. A file counts as generated when it is a lockfile (`package-lock.json`, `pnpm-lock.yaml`, …), minified (`*.min.js`, `*.min.css`, or any code file whose lines average more than 255 characters, as `scc` does; Markdown and TeX are exempt because one-line paragraphs are normal there), has `Code generated`, `DO NOT EDIT`, `@generated` or `auto-generated` in its first five lines, or is marked `linguist-generated` or `linguist-vendored` in `.gitattributes`, the same markers GitHub's language bar respects. Folders like `vendor/` are not skipped by name; mark them in `.gitattributes` if they should not count.
- **Data and docs languages are skipped** unless you pass `-d` / `--data`: JSON, YAML, TOML, XML and Markdown. Like GitHub's language bar, the default shows programming and markup languages only, so shares reflect code. The note under the table says how many files were left out.
- **Excluded with `-x` / `--exclude`**: comma-separated patterns, or repeat `-x`. A plain name or glob matches any file or folder name at any depth (`evals`, `*.sql`, `test*`); a pattern with a `/` matches a path from the root (`crates/app-tui`, `crates/*/tests`). The note under the table counts excluded files, so a pattern that matches nothing is easy to spot.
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

Flags: `-a` (count ignored and hidden files), `-g` (count generated files), `-d` (count data and docs languages), `-x PATTERNS` (leave files out), `--dirs[=N]`, `--top[=N]`, `--sort=KEY`, `--tui`, `-j`, `-h`. Run `loc --help` for the full description. Set [`NO_COLOR`](https://no-color.org) to turn off the colored bar. Colors need a terminal with 24-bit color support (iTerm2, Ghostty, WezTerm, kitty, recent Terminal.app). Remote clones run with `GIT_TERMINAL_PROMPT=0`, so a missing or private repo fails fast instead of asking for a password; use an SSH URL for private repos.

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
