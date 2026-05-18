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
	// rootCmd.AddCommand(branchesCmd)
}
