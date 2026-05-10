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
