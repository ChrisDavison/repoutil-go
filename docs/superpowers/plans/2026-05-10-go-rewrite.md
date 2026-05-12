# repoutil Go Rewrite Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rewrite repoutil in Go with flattened CLI commands, TOML config supporting named groups, and a `--group` flag for targeting subsets of repos.

**Architecture:** Cobra CLI with global flags dispatches to commands; each command loads repos from config (filtered by group), fans out goroutines via a semaphore-bounded pool, collects results in stable order, and prints as text or JSON. Config, git subprocess helpers, and output formatting live in separate packages.

**Tech Stack:** Go, `github.com/spf13/cobra`, `github.com/BurntSushi/toml`, stdlib only otherwise.

---

## File Map

| File | Responsibility |
|------|---------------|
| `main.go` | Entry point, calls `cmd.Execute()` |
| `cmd/root.go` | Cobra root, global flags, `getRepos()`, `runParallel()`, `printOutput()` |
| `cmd/list.go` | `list` command |
| `cmd/add.go` | `add` command |
| `cmd/stat.go` | `stat` command |
| `cmd/branchstat.go` | `branchstat` command |
| `cmd/fetch.go` | `fetch` command |
| `cmd/pull.go` | `pull` command |
| `cmd/push.go` | `push` command |
| `cmd/sync.go` | `sync` command (fetch + pull) |
| `cmd/branches.go` | `branches` command |
| `cmd/stashcount.go` | `stashcount` command |
| `config/config.go` | TOML struct, Load/Save, `Repos()`, `AddToDefault()`, `scanDir()` |
| `config/config_test.go` | Tests for config logic |
| `git/git.go` | `exec.Command` wrappers + exported parsers |
| `git/git_test.go` | Tests for `ParseStatusLines`, `ParseBranchStat` |
| `output/output.go` | ANSI colors, TTY detection, `CommonPrefix`, `StripPrefix`, JSON |
| `output/output_test.go` | Tests for `CommonPrefix`, `StripPrefix` |

---

## Task 1: Create branch and Go module scaffold

**Files:**
- Delete: `src/`, `build.rs`, `Cargo.toml`, `Cargo.lock`, `completions/`
- Create: `go.mod`, directory structure

- [ ] **Step 1: Create the git branch**

```bash
git checkout -b go-rewrite
```

- [ ] **Step 2: Remove Rust artifacts**

```bash
rm -rf src/ build.rs Cargo.toml Cargo.lock completions/
```

- [ ] **Step 3: Initialise the Go module and fetch dependencies**

```bash
go mod init github.com/chrisdavison/repoutil
go get github.com/spf13/cobra@latest
go get github.com/BurntSushi/toml@latest
go mod tidy
```

- [ ] **Step 4: Create directory structure**

```bash
mkdir -p cmd config git output
```

- [ ] **Step 5: Verify module is correct**

```bash
cat go.mod
```

Expected: module line `module github.com/chrisdavison/repoutil` and `go 1.2x`.

- [ ] **Step 6: Commit scaffold**

```bash
git add go.mod go.sum
git commit -m "chore: init Go module, remove Rust source"
```

---

## Task 2: Config package

**Files:**
- Create: `config/config.go`
- Create: `config/config_test.go`

- [ ] **Step 1: Write failing tests**

Create `config/config_test.go`:

```go
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRepos_NoGroup(t *testing.T) {
	cfg := &Config{
		Groups: []Group{
			{Name: "personal", Paths: []string{"/home/user/code/a", "/home/user/code/b"}},
			{Name: "work", Paths: []string{"/home/user/work/c"}},
		},
	}
	repos, err := cfg.Repos("")
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 3 {
		t.Errorf("expected 3 repos, got %d: %v", len(repos), repos)
	}
}

func TestRepos_WithGroup(t *testing.T) {
	cfg := &Config{
		Groups: []Group{
			{Name: "personal", Paths: []string{"/home/user/code/a", "/home/user/code/b"}},
			{Name: "work", Paths: []string{"/home/user/work/c"}},
		},
	}
	repos, err := cfg.Repos("work")
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 1 || repos[0] != "/home/user/work/c" {
		t.Errorf("unexpected repos: %v", repos)
	}
}

func TestRepos_UnknownGroup(t *testing.T) {
	cfg := &Config{
		Groups: []Group{
			{Name: "personal", Paths: []string{"/home/user/code/a"}},
		},
	}
	repos, err := cfg.Repos("nonexistent")
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 0 {
		t.Errorf("expected 0 repos, got %d", len(repos))
	}
}

func TestAddToDefault_CreatesGroup(t *testing.T) {
	cfg := &Config{}
	cfg.AddToDefault("/home/user/code/new-repo")
	if len(cfg.Groups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(cfg.Groups))
	}
	if len(cfg.Groups[0].Paths) != 1 || cfg.Groups[0].Paths[0] != "/home/user/code/new-repo" {
		t.Errorf("unexpected paths: %v", cfg.Groups[0].Paths)
	}
}

func TestAddToDefault_AppendsToExisting(t *testing.T) {
	cfg := &Config{
		Groups: []Group{
			{Name: "", Paths: []string{"/existing"}},
		},
	}
	cfg.AddToDefault("/new")
	if len(cfg.Groups[0].Paths) != 2 {
		t.Errorf("expected 2 paths, got %d: %v", len(cfg.Groups[0].Paths), cfg.Groups[0].Paths)
	}
	if cfg.Groups[0].Paths[1] != "/new" {
		t.Errorf("unexpected second path: %s", cfg.Groups[0].Paths[1])
	}
}

func TestScanDir(t *testing.T) {
	tmp := t.TempDir()
	os.MkdirAll(filepath.Join(tmp, "a", ".git"), 0755)
	os.MkdirAll(filepath.Join(tmp, "b", ".git"), 0755)
	os.MkdirAll(filepath.Join(tmp, "excluded", ".git"), 0755)
	os.MkdirAll(filepath.Join(tmp, "c"), 0755) // not a repo

	repos, err := scanDir(tmp, []string{filepath.Join(tmp, "excluded")})
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 2 {
		t.Errorf("expected 2 repos, got %d: %v", len(repos), repos)
	}
}

func TestScanDir_NoNested(t *testing.T) {
	tmp := t.TempDir()
	// outer is a repo; inner should NOT be returned (skip-dir after finding .git)
	os.MkdirAll(filepath.Join(tmp, "outer", ".git"), 0755)
	os.MkdirAll(filepath.Join(tmp, "outer", "inner", ".git"), 0755)

	repos, err := scanDir(tmp, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 1 {
		t.Errorf("expected 1 repo (no nesting), got %d: %v", len(repos), repos)
	}
}

func TestLoadSave_RoundTrip(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "config.toml")

	orig := &Config{
		Groups: []Group{
			{Name: "personal", Paths: []string{"/a", "/b"}, Scan: []string{"/c"}},
		},
	}
	if err := saveToPath(orig, path); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadFromPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Groups) != 1 || loaded.Groups[0].Name != "personal" {
		t.Errorf("round-trip failed: %+v", loaded)
	}
	if len(loaded.Groups[0].Paths) != 2 {
		t.Errorf("paths round-trip failed: %v", loaded.Groups[0].Paths)
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
go test ./config/...
```

Expected: compile error (types not defined yet).

- [ ] **Step 3: Implement config/config.go**

```go
package config

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

type Group struct {
	Name    string   `toml:"name"`
	Paths   []string `toml:"paths"`
	Scan    []string `toml:"scan"`
	Exclude []string `toml:"exclude"`
}

type Config struct {
	Groups []Group `toml:"group"`
}

func ConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".repoutilrc.toml")
}

func Load() (*Config, error) {
	return loadFromPath(ConfigPath())
}

func loadFromPath(path string) (*Config, error) {
	var cfg Config
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		if os.IsNotExist(err) {
			return &Config{}, nil
		}
		return nil, err
	}
	return &cfg, nil
}

func Save(cfg *Config) error {
	return saveToPath(cfg, ConfigPath())
}

func saveToPath(cfg *Config, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return toml.NewEncoder(f).Encode(cfg)
}

func expandHome(p string) string {
	if strings.HasPrefix(p, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, p[2:])
	}
	return p
}

// Repos returns all repo paths for the given group name.
// If groupName is "", all groups are included.
func (cfg *Config) Repos(groupName string) ([]string, error) {
	var groups []Group
	if groupName == "" {
		groups = cfg.Groups
	} else {
		for _, g := range cfg.Groups {
			if g.Name == groupName || (groupName == "default" && g.Name == "") {
				groups = append(groups, g)
				break
			}
		}
	}

	seen := map[string]bool{}
	var repos []string

	for _, g := range groups {
		for _, p := range g.Paths {
			p = expandHome(p)
			if !seen[p] {
				seen[p] = true
				repos = append(repos, p)
			}
		}
		for _, scan := range g.Scan {
			scan = expandHome(scan)
			excludes := make([]string, len(g.Exclude))
			for i, e := range g.Exclude {
				excludes[i] = expandHome(e)
			}
			found, err := scanDir(scan, excludes)
			if err != nil {
				return nil, err
			}
			for _, p := range found {
				if !seen[p] {
					seen[p] = true
					repos = append(repos, p)
				}
			}
		}
	}

	sort.Strings(repos)
	return repos, nil
}

func scanDir(root string, excludes []string) ([]string, error) {
	var repos []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		for _, ex := range excludes {
			if path == ex || strings.HasPrefix(path, ex+string(filepath.Separator)) {
				return filepath.SkipDir
			}
		}
		if _, err := os.Stat(filepath.Join(path, ".git")); err == nil {
			repos = append(repos, path)
			return filepath.SkipDir
		}
		return nil
	})
	return repos, err
}

// AddToDefault appends path to the group with name "" or "default",
// creating it if none exists.
func (cfg *Config) AddToDefault(path string) {
	for i, g := range cfg.Groups {
		if g.Name == "" || g.Name == "default" {
			cfg.Groups[i].Paths = append(cfg.Groups[i].Paths, path)
			return
		}
	}
	cfg.Groups = append(cfg.Groups, Group{Paths: []string{path}})
}
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
go test ./config/... -v
```

Expected: all tests PASS.

- [ ] **Step 5: Commit**

```bash
git add config/
git commit -m "feat: config package with TOML load/save and group-based repo discovery"
```

---

## Task 3: Output package

**Files:**
- Create: `output/output.go`
- Create: `output/output_test.go`

- [ ] **Step 1: Write failing tests**

Create `output/output_test.go`:

```go
package output

import (
	"testing"
)

func TestCommonPrefix(t *testing.T) {
	tests := []struct {
		paths []string
		want  string
	}{
		{[]string{"/home/user/code/a", "/home/user/code/b"}, "/home/user/code"},
		{[]string{"/home/user/code/a"}, "/home/user/code/a"},
		{[]string{"/a/b", "/c/d"}, ""},
		{[]string{}, ""},
		{[]string{"/home/user/work/api", "/home/user/code/repo"}, "/home/user"},
	}
	for _, tt := range tests {
		got := CommonPrefix(tt.paths)
		if got != tt.want {
			t.Errorf("CommonPrefix(%v) = %q, want %q", tt.paths, got, tt.want)
		}
	}
}

func TestStripPrefix_Normal(t *testing.T) {
	got := StripPrefix("/home/user/code/repo", "/home/user")
	if got != "code/repo" {
		t.Errorf("got %q, want %q", got, "code/repo")
	}
}

func TestStripPrefix_EmptyPrefix(t *testing.T) {
	got := StripPrefix("/home/user/code/repo", "")
	if got != "/home/user/code/repo" {
		t.Errorf("got %q, want %q", got, "/home/user/code/repo")
	}
}

func TestStripPrefix_SameAsPrefix(t *testing.T) {
	// Single repo case: prefix == path → return base name
	got := StripPrefix("/home/user/code/repo", "/home/user/code/repo")
	if got != "repo" {
		t.Errorf("got %q, want %q", got, "repo")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
go test ./output/...
```

Expected: compile error.

- [ ] **Step 3: Implement output/output.go**

```go
package output

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	Reset  = "\033[0m"
	Bold   = "\033[1m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Purple = "\033[35m"
)

type ColorMode int

const (
	ColorAuto ColorMode = iota
	ColorAlways
	ColorNever
)

var colorMode ColorMode
var jsonMode bool

func SetColor(mode ColorMode) { colorMode = mode }
func SetJSON(v bool)          { jsonMode = v }
func JSONMode() bool          { return jsonMode }

func IsColor() bool {
	switch colorMode {
	case ColorAlways:
		return true
	case ColorNever:
		return false
	default:
		fi, err := os.Stdout.Stat()
		if err != nil {
			return false
		}
		return (fi.Mode() & os.ModeCharDevice) != 0
	}
}

func Colorize(color, s string) string {
	if !IsColor() {
		return s
	}
	return color + s + Reset
}

// CommonPrefix returns the longest common directory prefix of all paths,
// comparing path components. Returns "" if paths have no shared ancestor
// beyond the filesystem root.
func CommonPrefix(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	sep := string(filepath.Separator)
	split := func(p string) []string {
		return strings.Split(filepath.Clean(p), sep)
	}
	parts := make([][]string, len(paths))
	for i, p := range paths {
		parts[i] = split(p)
	}
	minLen := len(parts[0])
	for _, p := range parts[1:] {
		if len(p) < minLen {
			minLen = len(p)
		}
	}
	var common []string
	for i := 0; i < minLen; i++ {
		comp := parts[0][i]
		allMatch := true
		for _, p := range parts[1:] {
			if p[i] != comp {
				allMatch = false
				break
			}
		}
		if !allMatch {
			break
		}
		common = append(common, comp)
	}
	result := strings.Join(common, sep)
	if result == "" || result == sep {
		return ""
	}
	return result
}

// StripPrefix strips the common prefix from path for display.
// If path == prefix (single-repo case), returns the base name.
func StripPrefix(path, prefix string) string {
	if prefix == "" {
		return path
	}
	rel, err := filepath.Rel(prefix, path)
	if err != nil || rel == "." {
		return filepath.Base(path)
	}
	return rel
}

type Item struct {
	Title    string `json:"title"`
	Arg      string `json:"arg"`
	Subtitle string `json:"subtitle,omitempty"`
}

func PrintJSON(items []Item) {
	out := struct {
		Items []Item `json:"items"`
	}{Items: items}
	enc, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(enc))
}
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
go test ./output/... -v
```

Expected: all tests PASS.

- [ ] **Step 5: Commit**

```bash
git add output/
git commit -m "feat: output package with ANSI colors, TTY detection, JSON formatting"
```

---

## Task 4: Git package

**Files:**
- Create: `git/git.go`
- Create: `git/git_test.go`

- [ ] **Step 1: Write failing tests for parsers**

Create `git/git_test.go`:

```go
package git

import (
	"testing"
)

func TestParseStatusLines_WithChanges(t *testing.T) {
	raw := " M file1.go\x00?? file2.txt\x00 D old.go\x00"
	lines := ParseStatusLines(raw)
	if len(lines) != 3 {
		t.Errorf("expected 3 lines, got %d: %v", len(lines), lines)
	}
	if lines[0] != " M file1.go" {
		t.Errorf("unexpected first line: %q", lines[0])
	}
}

func TestParseStatusLines_Empty(t *testing.T) {
	lines := ParseStatusLines("")
	if len(lines) != 0 {
		t.Errorf("expected 0 lines, got %d", len(lines))
	}
}

func TestParseBranchStat_AheadBehind(t *testing.T) {
	input := "## main...origin/main [ahead 2, behind 1]\n M file1.go\n?? newfile.txt\n M file2.go"
	info := ParseBranchStat(input)
	if info.Ahead != 2 {
		t.Errorf("ahead: got %d, want 2", info.Ahead)
	}
	if info.Behind != 1 {
		t.Errorf("behind: got %d, want 1", info.Behind)
	}
	if info.Modified != 2 {
		t.Errorf("modified: got %d, want 2", info.Modified)
	}
	if info.Untracked != 1 {
		t.Errorf("untracked: got %d, want 1", info.Untracked)
	}
}

func TestParseBranchStat_Clean(t *testing.T) {
	input := "## main...origin/main"
	info := ParseBranchStat(input)
	if info.Ahead != 0 || info.Behind != 0 || info.Modified != 0 || info.Untracked != 0 {
		t.Errorf("expected all zeros for clean repo, got %+v", info)
	}
}

func TestParseBranchStat_AheadOnly(t *testing.T) {
	input := "## feature...origin/feature [ahead 3]"
	info := ParseBranchStat(input)
	if info.Ahead != 3 {
		t.Errorf("ahead: got %d, want 3", info.Ahead)
	}
	if info.Behind != 0 {
		t.Errorf("behind: got %d, want 0", info.Behind)
	}
}

func TestParseBranchStat_NoTracking(t *testing.T) {
	// Branch with no upstream tracking info
	input := "## main\n M file.go"
	info := ParseBranchStat(input)
	if info.Ahead != 0 || info.Behind != 0 {
		t.Errorf("no tracking should give 0 ahead/behind, got %+v", info)
	}
	if info.Modified != 1 {
		t.Errorf("modified: got %d, want 1", info.Modified)
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
go test ./git/...
```

Expected: compile error.

- [ ] **Step 3: Implement git/git.go**

```go
package git

import (
	"bytes"
	"os/exec"
	"strconv"
	"strings"
)

// BranchInfo holds the parsed output of `git status -b --porcelain=v1`.
type BranchInfo struct {
	Ahead     int
	Behind    int
	Modified  int
	Untracked int
}

func run(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	return strings.TrimSpace(out.String()), err
}

// Branch returns the current branch name, or "HEAD" if detached.
func Branch(dir string) string {
	out, err := run(dir, "symbolic-ref", "--short", "HEAD")
	if err != nil {
		return "HEAD"
	}
	return out
}

// ShortHash returns the abbreviated commit hash.
func ShortHash(dir string) string {
	out, _ := run(dir, "rev-parse", "--short", "HEAD")
	return out
}

// ParseStatusLines parses null-separated `git status --porcelain=v1 -z` output.
func ParseStatusLines(raw string) []string {
	if raw == "" {
		return nil
	}
	return strings.Split(strings.TrimRight(raw, "\x00"), "\x00")
}

// StatusLines runs git and returns parsed status lines.
func StatusLines(dir string) []string {
	cmd := exec.Command("git", "status", "--porcelain=v1", "-z")
	cmd.Dir = dir
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Run()
	return ParseStatusLines(out.String())
}

// ParseBranchStat parses `git status -b --porcelain=v1` output into a BranchInfo.
func ParseBranchStat(out string) *BranchInfo {
	info := &BranchInfo{}
	lines := strings.Split(out, "\n")
	for i, line := range lines {
		if i == 0 {
			if idx := strings.Index(line, "["); idx != -1 {
				end := strings.Index(line, "]")
				if end == -1 {
					continue
				}
				bracket := line[idx+1 : end]
				for _, part := range strings.Split(bracket, ", ") {
					part = strings.TrimSpace(part)
					if strings.HasPrefix(part, "ahead ") {
						info.Ahead, _ = strconv.Atoi(strings.TrimPrefix(part, "ahead "))
					} else if strings.HasPrefix(part, "behind ") {
						info.Behind, _ = strconv.Atoi(strings.TrimPrefix(part, "behind "))
					}
				}
			}
			continue
		}
		if len(line) < 2 {
			continue
		}
		if line[0] == '?' && line[1] == '?' {
			info.Untracked++
		} else {
			info.Modified++
		}
	}
	return info
}

// BranchStat runs git and returns a BranchInfo.
func BranchStat(dir string) *BranchInfo {
	out, _ := run(dir, "status", "-b", "--porcelain=v1")
	return ParseBranchStat(out)
}

// LocalBranches returns local branch names.
func LocalBranches(dir string) []string {
	out, err := run(dir, "branch", "--format=%(refname:short)")
	if err != nil || out == "" {
		return nil
	}
	return strings.Split(out, "\n")
}

// StashCount returns the number of stashes.
func StashCount(dir string) int {
	out, err := run(dir, "stash", "list")
	if err != nil || out == "" {
		return 0
	}
	return len(strings.Split(out, "\n"))
}

// Fetch runs git fetch --all --tags.
func Fetch(dir string) error {
	cmd := exec.Command("git", "fetch", "--all", "--tags")
	cmd.Dir = dir
	return cmd.Run()
}

// Pull runs git pull --rebase and returns combined output.
func Pull(dir string) string {
	out, _ := run(dir, "pull", "--rebase")
	return out
}

// Push runs git push --all --tags and returns combined output.
func Push(dir string) string {
	out, _ := run(dir, "push", "--all", "--tags")
	return out
}

// IsRepo returns true if dir contains a .git directory or file.
func IsRepo(dir string) bool {
	_, err := run(dir, "rev-parse", "--git-dir")
	return err == nil
}
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
go test ./git/... -v
```

Expected: all tests PASS.

- [ ] **Step 5: Commit**

```bash
git add git/
git commit -m "feat: git package with subprocess wrappers and testable parsers"
```

---

## Task 5: Root command, parallel runner, and list command

**Files:**
- Create: `cmd/root.go`
- Create: `cmd/list.go`

- [ ] **Step 1: Create cmd/root.go**

```go
package cmd

import (
	"fmt"
	"runtime"
	"strings"
	"sync"

	"github.com/chrisdavison/repoutil-go/config"
	"github.com/chrisdavison/repoutil-go/output"
	"github.com/spf13/cobra"
)

var (
	globalGroup   string
	globalColor   string
	globalThreads int
	globalJSON    bool
)

type parallelResult struct {
	path string
	out  string
	err  error
}

var rootCmd = &cobra.Command{
	Use:   "repoutil",
	Short: "Multi-repository management utility",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		switch globalColor {
		case "always":
			output.SetColor(output.ColorAlways)
		case "never":
			output.SetColor(output.ColorNever)
		default:
			output.SetColor(output.ColorAuto)
		}
		output.SetJSON(globalJSON)
		return nil
	},
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&globalGroup, "group", "g", "", "restrict to repos in named group")
	rootCmd.PersistentFlags().StringVar(&globalColor, "color", "auto", "color output (auto|always|never)")
	rootCmd.PersistentFlags().IntVar(&globalThreads, "threads", 0, "max parallel goroutines (0 = NumCPU)")
	rootCmd.PersistentFlags().BoolVar(&globalJSON, "json", false, "output as JSON")
}

func Execute() error {
	return rootCmd.Execute()
}

func getRepos() (repos []string, prefix string, err error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, "", err
	}
	repos, err = cfg.Repos(globalGroup)
	if err != nil {
		return nil, "", err
	}
	prefix = output.CommonPrefix(repos)
	return repos, prefix, nil
}

func runParallel(repos []string, fn func(string) (string, error)) []parallelResult {
	n := globalThreads
	if n <= 0 {
		n = runtime.NumCPU()
	}
	results := make([]parallelResult, len(repos))
	sem := make(chan struct{}, n)
	var wg sync.WaitGroup
	for i, repo := range repos {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, repo string) {
			defer wg.Done()
			defer func() { <-sem }()
			out, err := fn(repo)
			results[i] = parallelResult{path: repo, out: out, err: err}
		}(i, repo)
	}
	wg.Wait()
	return results
}

// printOutput prints results as text or JSON. In JSON mode, newlines in out
// are collapsed to " | " for a compact subtitle.
func printOutput(results []parallelResult, prefix string) {
	if globalJSON {
		var items []output.Item
		for _, r := range results {
			if r.out == "" || r.err != nil {
				continue
			}
			items = append(items, output.Item{
				Title:    output.StripPrefix(r.path, prefix),
				Arg:      r.path,
				Subtitle: strings.ReplaceAll(r.out, "\n", " | "),
			})
		}
		output.PrintJSON(items)
		return
	}
	for _, r := range results {
		if r.out == "" || r.err != nil {
			continue
		}
		fmt.Println(r.out)
	}
}
```

- [ ] **Step 2: Create cmd/list.go**

```go
package cmd

import (
	"fmt"

	"github.com/chrisdavison/repoutil-go/output"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls", "l"},
	Short:   "List all tracked repos",
	RunE: func(cmd *cobra.Command, args []string) error {
		repos, prefix, err := getRepos()
		if err != nil {
			return err
		}
		if globalJSON {
			items := make([]output.Item, len(repos))
			for i, r := range repos {
				items[i] = output.Item{
					Title: output.StripPrefix(r, prefix),
					Arg:   r,
				}
			}
			output.PrintJSON(items)
			return nil
		}
		for _, r := range repos {
			fmt.Println(output.StripPrefix(r, prefix))
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
```

- [ ] **Step 3: Verify compilation**

```bash
go build ./...
```

Expected: no errors.

- [ ] **Step 4: Commit**

```bash
git add cmd/root.go cmd/list.go
git commit -m "feat: root command with parallel runner and list command"
```

---

## Task 6: add command

**Files:**
- Create: `cmd/add.go`

- [ ] **Step 1: Create cmd/add.go**

```go
package cmd

import (
	"fmt"
	"os"

	"github.com/chrisdavison/repoutil-go/config"
	"github.com/chrisdavison/repoutil-go/git"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:     "add",
	Aliases: []string{"a"},
	Short:   "Add current directory to the default group in config",
	RunE: func(cmd *cobra.Command, args []string) error {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		if !git.IsRepo(cwd) {
			return fmt.Errorf("%s is not a git repository", cwd)
		}
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		repos, err := cfg.Repos("")
		if err != nil {
			return err
		}
		for _, r := range repos {
			if r == cwd {
				fmt.Printf("%s is already tracked\n", cwd)
				return nil
			}
		}
		cfg.AddToDefault(cwd)
		if err := config.Save(cfg); err != nil {
			return err
		}
		fmt.Printf("Added %s\n", cwd)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
```

- [ ] **Step 2: Verify compilation**

```bash
go build ./...
```

Expected: no errors.

- [ ] **Step 3: Commit**

```bash
git add cmd/add.go
git commit -m "feat: add command to register current repo in config"
```

---

## Task 7: stat command

**Files:**
- Create: `cmd/stat.go`

- [ ] **Step 1: Create cmd/stat.go**

```go
package cmd

import (
	"fmt"
	"strings"

	"github.com/chrisdavison/repoutil-go/git"
	"github.com/chrisdavison/repoutil-go/output"
	"github.com/spf13/cobra"
)

var statCmd = &cobra.Command{
	Use:     "stat",
	Aliases: []string{"s", "st"},
	Short:   "Show short status for repos with changes",
	RunE: func(cmd *cobra.Command, args []string) error {
		repos, prefix, err := getRepos()
		if err != nil {
			return err
		}
		results := runParallel(repos, func(path string) (string, error) {
			lines := git.StatusLines(path)
			if len(lines) == 0 {
				return "", nil
			}
			branch := git.Branch(path)
			hash := git.ShortHash(path)
			display := output.StripPrefix(path, prefix)
			header := fmt.Sprintf("%s %s %s",
				output.Colorize(output.Purple, display),
				output.Colorize(output.Blue, branch),
				output.Colorize(output.Yellow, hash),
			)
			return header + "\n" + strings.Join(lines, "\n"), nil
		})
		printOutput(results, prefix)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(statCmd)
}
```

- [ ] **Step 2: Build and smoke-test**

```bash
go build -o /tmp/repoutil . && /tmp/repoutil stat
```

Expected: repos with changes are listed; clean repos are silent.

- [ ] **Step 3: Commit**

```bash
git add cmd/stat.go
git commit -m "feat: stat command"
```

---

## Task 8: branchstat command

**Files:**
- Create: `cmd/branchstat.go`

- [ ] **Step 1: Create cmd/branchstat.go**

```go
package cmd

import (
	"fmt"
	"strings"

	"github.com/chrisdavison/repoutil-go/git"
	"github.com/chrisdavison/repoutil-go/output"
	"github.com/spf13/cobra"
)

var branchstatCmd = &cobra.Command{
	Use:     "branchstat",
	Aliases: []string{"bs"},
	Short:   "Show ahead/behind/modified/untracked summary per repo",
	RunE: func(cmd *cobra.Command, args []string) error {
		repos, prefix, err := getRepos()
		if err != nil {
			return err
		}
		results := runParallel(repos, func(path string) (string, error) {
			info := git.BranchStat(path)
			if info.Ahead == 0 && info.Behind == 0 && info.Modified == 0 && info.Untracked == 0 {
				return "", nil
			}
			display := output.StripPrefix(path, prefix)
			var parts []string
			if info.Ahead > 0 {
				parts = append(parts, output.Colorize(output.Blue, fmt.Sprintf("↑%d", info.Ahead)))
			}
			if info.Behind > 0 {
				parts = append(parts, output.Colorize(output.Blue, fmt.Sprintf("↓%d", info.Behind)))
			}
			if info.Modified > 0 {
				parts = append(parts, output.Colorize(output.Green, fmt.Sprintf("±%d", info.Modified)))
			}
			if info.Untracked > 0 {
				parts = append(parts, output.Colorize(output.Yellow, fmt.Sprintf("?%d", info.Untracked)))
			}
			return fmt.Sprintf("%s %s",
				output.Colorize(output.Purple, display),
				strings.Join(parts, " "),
			), nil
		})
		printOutput(results, prefix)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(branchstatCmd)
}
```

- [ ] **Step 2: Build and smoke-test**

```bash
go build -o /tmp/repoutil . && /tmp/repoutil branchstat
```

Expected: repos with ahead/behind/modified/untracked counts displayed; clean repos silent.

- [ ] **Step 3: Commit**

```bash
git add cmd/branchstat.go
git commit -m "feat: branchstat command"
```

---

## Task 9: fetch, pull, push, sync commands

**Files:**
- Create: `cmd/fetch.go`
- Create: `cmd/pull.go`
- Create: `cmd/push.go`
- Create: `cmd/sync.go`

- [ ] **Step 1: Create cmd/fetch.go**

```go
package cmd

import (
	"fmt"

	"github.com/chrisdavison/repoutil-go/git"
	"github.com/chrisdavison/repoutil-go/output"
	"github.com/spf13/cobra"
)

var fetchCmd = &cobra.Command{
	Use:     "fetch",
	Aliases: []string{"f"},
	Short:   "Fetch all branches and tags for all repos",
	RunE: func(cmd *cobra.Command, args []string) error {
		repos, prefix, err := getRepos()
		if err != nil {
			return err
		}
		results := runParallel(repos, func(path string) (string, error) {
			if err := git.Fetch(path); err != nil {
				return fmt.Sprintf("%s fetch failed: %v",
					output.StripPrefix(path, prefix), err), nil
			}
			return "", nil
		})
		printOutput(results, prefix)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(fetchCmd)
}
```

- [ ] **Step 2: Create cmd/pull.go**

```go
package cmd

import (
	"fmt"
	"strings"

	"github.com/chrisdavison/repoutil-go/git"
	"github.com/chrisdavison/repoutil-go/output"
	"github.com/spf13/cobra"
)

var pullCmd = &cobra.Command{
	Use:     "pull",
	Aliases: []string{"pu"},
	Short:   "Pull with rebase for all repos",
	RunE: func(cmd *cobra.Command, args []string) error {
		repos, prefix, err := getRepos()
		if err != nil {
			return err
		}
		results := runParallel(repos, func(path string) (string, error) {
			out := git.Pull(path)
			if out == "" || strings.Contains(out, "up to date") {
				return "", nil
			}
			display := output.StripPrefix(path, prefix)
			return fmt.Sprintf("%s\n%s", output.Colorize(output.Purple, display), out), nil
		})
		printOutput(results, prefix)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(pullCmd)
}
```

- [ ] **Step 3: Create cmd/push.go**

```go
package cmd

import (
	"fmt"

	"github.com/chrisdavison/repoutil-go/git"
	"github.com/chrisdavison/repoutil-go/output"
	"github.com/spf13/cobra"
)

var pushCmd = &cobra.Command{
	Use:     "push",
	Aliases: []string{"p"},
	Short:   "Push all branches and tags for all repos",
	RunE: func(cmd *cobra.Command, args []string) error {
		repos, prefix, err := getRepos()
		if err != nil {
			return err
		}
		results := runParallel(repos, func(path string) (string, error) {
			out := git.Push(path)
			if out == "" {
				return "", nil
			}
			display := output.StripPrefix(path, prefix)
			return fmt.Sprintf("%s\n%s", output.Colorize(output.Purple, display), out), nil
		})
		printOutput(results, prefix)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(pushCmd)
}
```

- [ ] **Step 4: Create cmd/sync.go**

```go
package cmd

import (
	"fmt"
	"strings"

	"github.com/chrisdavison/repoutil-go/git"
	"github.com/chrisdavison/repoutil-go/output"
	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:     "sync",
	Aliases: []string{"sy"},
	Short:   "Fetch then pull --rebase for all repos",
	RunE: func(cmd *cobra.Command, args []string) error {
		repos, prefix, err := getRepos()
		if err != nil {
			return err
		}
		results := runParallel(repos, func(path string) (string, error) {
			display := output.StripPrefix(path, prefix)
			var msgs []string
			if err := git.Fetch(path); err != nil {
				msgs = append(msgs, fmt.Sprintf("fetch: %v", err))
			}
			if out := git.Pull(path); out != "" && !strings.Contains(out, "up to date") {
				msgs = append(msgs, out)
			}
			if len(msgs) == 0 {
				return "", nil
			}
			return fmt.Sprintf("%s\n%s",
				output.Colorize(output.Purple, display),
				strings.Join(msgs, "\n"),
			), nil
		})
		printOutput(results, prefix)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
}
```

- [ ] **Step 5: Build and verify**

```bash
go build ./...
```

Expected: clean compile.

- [ ] **Step 6: Commit**

```bash
git add cmd/fetch.go cmd/pull.go cmd/push.go cmd/sync.go
git commit -m "feat: fetch, pull, push, sync commands"
```

---

## Task 10: branches and stashcount commands

**Files:**
- Create: `cmd/branches.go`
- Create: `cmd/stashcount.go`

- [ ] **Step 1: Create cmd/branches.go**

```go
package cmd

import (
	"fmt"
	"strings"

	"github.com/chrisdavison/repoutil-go/git"
	"github.com/chrisdavison/repoutil-go/output"
	"github.com/spf13/cobra"
)

var branchesCmd = &cobra.Command{
	Use:     "branches",
	Aliases: []string{"b"},
	Short:   "List local branches for all repos",
	RunE: func(cmd *cobra.Command, args []string) error {
		repos, prefix, err := getRepos()
		if err != nil {
			return err
		}
		results := runParallel(repos, func(path string) (string, error) {
			branches := git.LocalBranches(path)
			if len(branches) == 0 {
				return "", nil
			}
			display := output.StripPrefix(path, prefix)
			return fmt.Sprintf("%s\n  %s",
				output.Colorize(output.Purple, display),
				strings.Join(branches, "\n  "),
			), nil
		})
		printOutput(results, prefix)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(branchesCmd)
}
```

- [ ] **Step 2: Create cmd/stashcount.go**

```go
package cmd

import (
	"fmt"

	"github.com/chrisdavison/repoutil-go/git"
	"github.com/chrisdavison/repoutil-go/output"
	"github.com/spf13/cobra"
)

var stashcountCmd = &cobra.Command{
	Use:     "stashcount",
	Aliases: []string{"sc"},
	Short:   "Show number of stashes per repo",
	RunE: func(cmd *cobra.Command, args []string) error {
		repos, prefix, err := getRepos()
		if err != nil {
			return err
		}
		results := runParallel(repos, func(path string) (string, error) {
			n := git.StashCount(path)
			if n == 0 {
				return "", nil
			}
			display := output.StripPrefix(path, prefix)
			return fmt.Sprintf("%s %s",
				output.Colorize(output.Purple, display),
				output.Colorize(output.Yellow, fmt.Sprintf("%d stashed", n)),
			), nil
		})
		printOutput(results, prefix)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(stashcountCmd)
}
```

- [ ] **Step 3: Build and verify**

```bash
go build ./...
```

Expected: clean compile.

- [ ] **Step 4: Commit**

```bash
git add cmd/branches.go cmd/stashcount.go
git commit -m "feat: branches and stashcount commands"
```

---

## Task 11: main.go and final verification

**Files:**
- Create: `main.go`

- [ ] **Step 1: Create main.go**

```go
package main

import (
	"fmt"
	"os"

	"github.com/chrisdavison/repoutil-go/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

- [ ] **Step 2: Build**

```bash
go build -o repoutil .
```

Expected: `repoutil` binary created.

- [ ] **Step 3: Run all tests**

```bash
go test ./...
```

Expected: all tests PASS.

- [ ] **Step 4: Smoke-test list**

```bash
./repoutil list
```

Expected: list of repos from `~/.repoutilrc.toml` (or empty if not created yet).

- [ ] **Step 5: Smoke-test stat**

```bash
./repoutil stat
./repoutil stat --color never
./repoutil stat --json
```

Expected: stat output; no ANSI with `--color never`; valid JSON with `--json`.

- [ ] **Step 6: Smoke-test group flag**

Add a test group to `~/.repoutilrc.toml` if not already present:

```toml
[[group]]
name = "test"
paths = ["."]
```

Then:

```bash
./repoutil list --group test
./repoutil stat --group test
```

Expected: only the current repo listed/checked.

- [ ] **Step 7: Smoke-test add**

```bash
cd /tmp && git init test-add-repo && cd test-add-repo
/path/to/repoutil add
```

Expected: "Added /tmp/test-add-repo" printed; path appears in `~/.repoutilrc.toml`.

- [ ] **Step 8: Smoke-test sync**

```bash
./repoutil sync
```

Expected: fetches and pulls repos; silent for up-to-date repos.

- [ ] **Step 9: Final commit**

```bash
git add main.go
git commit -m "feat: main.go; complete Go rewrite"
```
