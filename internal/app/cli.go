package app

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

type Runner struct {
	rootCmd *cobra.Command
}

func NewRunner() *Runner {
	r := &Runner{}
	r.rootCmd = &cobra.Command{
		Use:   Name,
		Short: "AI workflow Go CLI template",
		Long:  "Typer-like CLI starter built with Cobra and AI pairing best practices.",
	}

	r.rootCmd.PersistentFlags().BoolP("version", "v", false, "Show version and exit")
	r.rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		showVersion, err := cmd.Flags().GetBool("version")
		if err != nil {
			return err
		}
		if showVersion {
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n", Name, Version)
			os.Exit(0)
		}
		return nil
	}

	r.rootCmd.AddCommand(newGreetCmd())

	return r
}

func (r *Runner) Execute() error {
	return r.rootCmd.Execute()
}

func newGreetCmd() *cobra.Command {
	var name string
	cmd := &cobra.Command{
		Use:   "greet",
		Short: "Print a friendly greeting",
		RunE: func(cmd *cobra.Command, args []string) error {
			if name == "" {
				name = "friend"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "👋 Hello, %s!\n", name)
			return nil
		},
	}
	cmd.Flags().StringVarP(&name, "name", "n", "friend", "Name to greet")

	return cmd
}
