# repoutil Go Rewrite — Design Spec

_Date: 2026-05-10_

## Context

repoutil is a personal multi-repo management utility currently written in Rust. The rewrite goal is to simplify and extend:

- Drop Rust/Cargo build chain in favor of Go (easier to cross-compile, familiar tooling)
- Flatten the awkward `repoutil git <cmd>` nesting to `repoutil <cmd>`
- Replace the flat `~/.repoutilrc` text file with a TOML config supporting named groups
- Add `--group` flag so commands can target a subset of repos
- Drop the `dashboard` command (too complex, rarely used)
- Add a `sync` command (fetch + pull --rebase in one step)

## Config

**Location**: `~/.repoutilrc.toml`

**Format**:
```toml
[[group]]
name = "personal"
paths = ["~/code/repoutil", "~/code/logbook"]
scan = ["~/code"]           # recursively scan for .git dirs
exclude = ["~/code/archived"]

[[group]]
name = "work"
paths = ["~/work/api", "~/work/frontend"]
```

- A group with no `name` (or `name = "default"`) is the catch-all group
- `add` appends to the default group (or creates one if none exists)
- All groups are used when `--group` is not specified
- Paths support `~` expansion
- `scan` dirs are recursively walked; `exclude` patterns are subtracted

## CLI Commands

Global flags on all commands:
- `--group <name>` — restrict to repos in a named group
- `--color <auto|always|never>` — default auto (TTY detection)
- `--threads <n>` — goroutine pool size
- `--json` — output as JSON `{"items": [{"title":…,"arg":…,"subtitle":…}]}`

| Command      | Aliases      | Action                                      |
|--------------|--------------|---------------------------------------------|
| `stat`       | `s`, `st`    | Short status; only repos with changes shown |
| `branchstat` | `bs`         | Ahead↑/behind↓/modified±/untracked? per repo |
| `fetch`      | `f`          | `git fetch --all --tags`                    |
| `pull`       | `pu`         | `git pull --rebase`                         |
| `sync`       | `sy`         | fetch then pull --rebase                    |
| `push`       | `p`          | `git push --all --tags`                     |
| `branches`   | `b`          | List local branch names                     |
| `stashcount` | `sc`         | Count stashes per repo                      |
| `list`       | `ls`, `l`    | List all tracked repos                      |
| `add`        | `a`          | Add cwd to default group in config          |

## Architecture

```
repoutil-go/
├── main.go
├── cmd/
│   ├── root.go       # cobra root command, global flags, group filter
│   ├── stat.go
│   ├── branchstat.go
│   ├── fetch.go
│   ├── pull.go
│   ├── sync.go
│   ├── push.go
│   ├── branches.go
│   ├── stashcount.go
│   ├── list.go
│   └── add.go
├── config/
│   └── config.go     # TOML parse, group lookup, repo discovery, scan+exclude
├── git/
│   └── git.go        # exec.Command wrappers, output parsers
└── output/
    └── output.go     # ANSI colors, TTY detection, JSON mode
```

### Key patterns

**Parallelism**: Each command gets a `[]string` of repo paths. It fans out using goroutines + `sync.WaitGroup` (or a simple worker pool respecting `--threads`). Results are collected into a slice and printed in stable order (sort by path before printing).

**Git subprocess**: All git operations use `exec.Command("git", args...)` with `cmd.Dir = repoPath`. Stdout/stderr captured separately. Stderr suppressed for operations like `branchstat` where error means "nothing to show."

**Output**: Text mode prints `path: info` lines; ANSI colors applied when TTY detected. JSON mode emits Alfred-compatible `{"items":[…]}`. Common path prefix is stripped for display (same as current behavior).

**Config mutations** (`add`): Load TOML → mutate struct → marshal back → write file. No in-place text editing.

## Dependencies

- `github.com/spf13/cobra` — CLI
- `github.com/BurntSushi/toml` — config parsing/writing
- Standard library only otherwise (no go-git; shell out to system git)

## Verification

1. `go build ./...` — clean compile
2. `go test ./...` — unit tests for config parsing and git output parsing
3. Manual: `repoutil list`, `repoutil stat`, `repoutil branchstat`, `repoutil sync`, `repoutil stat --group personal`
4. `repoutil add` in a new git repo → confirm config updated
5. `repoutil stat --json` → valid JSON
6. `repoutil stat --color never` → no ANSI escapes in output
