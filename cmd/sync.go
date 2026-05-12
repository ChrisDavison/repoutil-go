package cmd

import (
	"fmt"
	"strings"

	"github.com/chrisdavison/repoutil-go/git"
	"github.com/chrisdavison/repoutil-go/output"
	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:     "sync",
	Aliases: []string{"sy"},
	Short:   "Fetch then pull --rebase for all repos",
	RunE: func(cmd *cobra.Command, args []string) error {
		repos, prefix, err := getRepos()
		if err != nil {
			return err
		}
		results := runParallel(repos, func(path string) (string, error) {
			display := output.StripPrefix(path, prefix)
			var msgs []string
			if err := git.Fetch(path); err != nil {
				msgs = append(msgs, fmt.Sprintf("fetch: %v", err))
			}
			if out := git.Pull(path); out != "" && !strings.Contains(out, "up to date") {
				msgs = append(msgs, out)
			}
			if len(msgs) == 0 {
				return "", nil
			}
			return fmt.Sprintf("%s\n%s",
				output.Colorize(output.Purple, display),
				strings.Join(msgs, "\n"),
			), nil
		})
		printOutput(results, prefix)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
}
