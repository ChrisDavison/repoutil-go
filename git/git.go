package git

import (
	"bytes"
	"fmt"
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

// runCombined captures stdout and stderr together (for user-visible output).
func runCombined(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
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
func ShortHash(dir string) (string, error) {
	return run(dir, "rev-parse", "--short", "HEAD")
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

// Fetch runs git fetch --all --tags; returns an error with stderr detail on failure.
func Fetch(dir string) error {
	out, err := runCombined(dir, "fetch", "--all", "--tags")
	if err != nil && out != "" {
		return fmt.Errorf("%w\n%s", err, out)
	}
	return err
}

// Pull runs git pull --rebase and returns combined stdout+stderr output.
func Pull(dir string) string {
	out, _ := runCombined(dir, "pull", "--rebase")
	return out
}

// Push runs git push --all --tags and returns combined stdout+stderr output.
func Push(dir string) string {
	out, _ := runCombined(dir, "push", "--all", "--tags")
	return out
}

// IsRepo returns true if dir is inside a git repository.
func IsRepo(dir string) bool {
	_, err := run(dir, "rev-parse", "--git-dir")
	return err == nil
}

// DefaultBranch returns "main" if it exists locally, otherwise "master".
func DefaultBranch(dir string) string {
	out, _ := run(dir, "branch", "--list", "main", "--format=%(refname:short)")
	if strings.TrimSpace(out) == "main" {
		return "main"
	}
	return "master"
}

// BranchMergeStatus returns local branches split into merged (ready to delete)
// and unmerged relative to base, excluding the base branch itself.
func BranchMergeStatus(dir, base string) (merged, unmerged []string) {
	filter := func(out string) []string {
		var result []string
		for _, b := range strings.Split(out, "\n") {
			b = strings.TrimSpace(b)
			if b != "" && b != base && !strings.Contains(b, "HEAD detached") && !strings.Contains(b, "no branch") {
				result = append(result, b)
			}
		}
		return result
	}
	if out, err := run(dir, "branch", "--merged", base, "--format=%(refname:short)", "--no-column"); err == nil && out != "" {
		merged = filter(out)
	}
	if out, err := run(dir, "branch", "--no-merged", base, "--format=%(refname:short)", "--no-column"); err == nil && out != "" {
		unmerged = filter(out)
	}
	return
}
