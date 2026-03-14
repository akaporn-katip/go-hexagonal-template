/*
Copyright © 2026 {{cookiecutter.author_name}} <{{cookiecutter.author_email}}>
*/
package cmd

import (
	"{{cookiecutter.module_name}}/cmd/migrate"
	"{{cookiecutter.module_name}}/cmd/serve"
	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() int {
	rootCmd := NewRootCmd()
	err := rootCmd.Execute()
	if err != nil {
		return 1
	}
	return 0
}

func NewRootCmd() *cobra.Command {
	var rootCmd = &cobra.Command{
		Use:              "{{cookiecutter.app_name}}",
		TraverseChildren: true,
	}

	rootCmd.AddCommand(serve.NewServeCmd())
	rootCmd.AddCommand(migrate.NewMigrateCmd())

	rootCmd.PersistentFlags().StringP("config", "c", "./config", "Config path")

	return rootCmd
}
