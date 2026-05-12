package cmd

import (
	"fmt"
	"strings"

	"github.com/chrisdavison/repoutil-go/git"
	"github.com/chrisdavison/repoutil-go/output"
	"github.com/spf13/cobra"
)

var statCmd = &cobra.Command{
	Use:     "stat",
	Aliases: []string{"s", "st"},
	Short:   "Show short status for repos with changes",
	RunE: func(cmd *cobra.Command, args []string) error {
		repos, prefix, err := getRepos()
		if err != nil {
			return err
		}
		results := runParallel(repos, func(path string) (string, error) {
			lines := git.StatusLines(path)
			if len(lines) == 0 {
				return "", nil
			}
			branch := git.Branch(path)
			hash, err := git.ShortHash(path)
			if err != nil {
				return "", err
			}
			display := output.StripPrefix(path, prefix)
			header := fmt.Sprintf("%s %s %s",
				output.Colorize(output.Purple, display),
				output.Colorize(output.Blue, branch),
				output.Colorize(output.Yellow, hash),
			)
			return header + "\n" + strings.Join(lines, "\n") + "\n", nil
		})
		printOutput(results, prefix)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(statCmd)
}
