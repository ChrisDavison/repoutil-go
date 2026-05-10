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
