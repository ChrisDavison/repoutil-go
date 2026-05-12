package cmd

import (
	"fmt"
	"strings"

	"github.com/chrisdavison/repoutil-go/git"
	"github.com/chrisdavison/repoutil-go/output"
	"github.com/spf13/cobra"
)

var branchstatCmd = &cobra.Command{
	Use:     "branchstat",
	Aliases: []string{"bs"},
	Short:   "Fetch, then show ahead/behind/modified/untracked and branch merge status per repo",
	RunE: func(cmd *cobra.Command, args []string) error {
		repos, prefix, err := getRepos()
		if err != nil {
			return err
		}
		results := runParallel(repos, func(path string) (string, error) {
			info := git.BranchStat(path)
			base := git.DefaultBranch(path)
			merged, unmerged := git.BranchMergeStatus(path, base)

			hasStatus := info.Ahead > 0 || info.Behind > 0 || info.Modified > 0 || info.Untracked > 0
			hasBranches := len(merged) > 0 || len(unmerged) > 0
			if !hasStatus && !hasBranches {
				return "", nil
			}

			display := output.StripPrefix(path, prefix)
			var parts []string
			if info.Ahead > 0 {
				parts = append(parts, output.Colorize(output.Blue, fmt.Sprintf("↑%d", info.Ahead)))
			}
			if info.Behind > 0 {
				parts = append(parts, output.Colorize(output.Blue, fmt.Sprintf("↓%d", info.Behind)))
			}
			if info.Modified > 0 {
				parts = append(parts, output.Colorize(output.Green, fmt.Sprintf("±%d", info.Modified)))
			}
			if info.Untracked > 0 {
				parts = append(parts, output.Colorize(output.Yellow, fmt.Sprintf("?%d", info.Untracked)))
			}
			if hasBranches {
				crosses := output.Colorize(output.Red, strings.Repeat("✗", len(unmerged)))
				ticks := output.Colorize(output.Red, strings.Repeat("✓", len(merged)))
				parts = append(parts, crosses+ticks)
			}
			return fmt.Sprintf("%-30s %s",
				output.Colorize(output.Purple, display),
				strings.Join(parts, " "),
			), nil
		})
		printOutput(results, prefix)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(branchstatCmd)
}
