package cmd

import (
	"fmt"

	"github.com/chrisdavison/repoutil-go/output"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls", "l"},
	Short:   "List all tracked repos",
	RunE: func(cmd *cobra.Command, args []string) error {
		repos, prefix, err := getRepos()
		if err != nil {
			return err
		}
		if globalJSON {
			items := make([]output.Item, len(repos))
			for i, r := range repos {
				items[i] = output.Item{
					Title: output.StripPrefix(r, prefix),
					Arg:   r,
				}
			}
			output.PrintJSON(items)
			return nil
		}
		for _, r := range repos {
			fmt.Println(output.StripPrefix(r, prefix))
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
