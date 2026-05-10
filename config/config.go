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
