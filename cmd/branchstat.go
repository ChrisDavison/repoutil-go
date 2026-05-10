package cmd

import (
	"fmt"
	"strings"

	"github.com/chrisdavison/repoutil/git"
	"github.com/chrisdavison/repoutil/output"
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
			git.Fetch(path) // best-effort; errors surfaced via fetch indicators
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
				parts = append(parts, strings.Repeat("❌", len(unmerged))+strings.Repeat("✅", len(merged)))
			}
			return fmt.Sprintf("%s %s",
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
