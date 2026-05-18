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
	// rootCmd.AddCommand(pullCmd)
}
