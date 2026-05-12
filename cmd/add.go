package cmd

import (
	"fmt"
	"os"

	"github.com/chrisdavison/repoutil-go/config"
	"github.com/chrisdavison/repoutil-go/git"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:     "add",
	Aliases: []string{"a"},
	Short:   "Add current directory to the default group in config",
	RunE: func(cmd *cobra.Command, args []string) error {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		if !git.IsRepo(cwd) {
			return fmt.Errorf("%s is not a git repository", cwd)
		}
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		repos, err := cfg.Repos("")
		if err != nil {
			return err
		}
		for _, r := range repos {
			if r == cwd {
				fmt.Printf("%s is already tracked\n", cwd)
				return nil
			}
		}
		cfg.AddToDefault(cwd)
		if err := config.Save(cfg); err != nil {
			return err
		}
		fmt.Printf("Added %s\n", cwd)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
