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
