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
	Cyan   = "\033[36m"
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
	if items == nil {
		items = []Item{}
	}
	out := struct {
		Items []Item `json:"items"`
	}{Items: items}
	enc, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(enc))
}
