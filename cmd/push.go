package cmd

import (
	"fmt"

	"github.com/chrisdavison/repoutil-go/git"
	"github.com/chrisdavison/repoutil-go/output"
	"github.com/spf13/cobra"
)

var pushCmd = &cobra.Command{
	Use:     "push",
	Aliases: []string{"p"},
	Short:   "Push all branches and tags for all repos",
	RunE: func(cmd *cobra.Command, args []string) error {
		repos, prefix, err := getRepos()
		if err != nil {
			return err
		}
		results := runParallel(repos, func(path string) (string, error) {
			out := git.Push(path)
			if out == "" {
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
	// rootCmd.AddCommand(pushCmd)
}
