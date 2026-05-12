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
