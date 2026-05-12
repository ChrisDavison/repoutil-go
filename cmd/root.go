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
