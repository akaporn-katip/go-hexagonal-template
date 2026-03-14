/*
Copyright © 2026 {{cookiecutter.author_name}} {{cookiecutter.author_email}}
*/
package serve

import (
	"{{cookiecutter.module_name}}/daemon"
	"github.com/spf13/cobra"
)

func NewServeCmd() *cobra.Command {
	var serveCmd = &cobra.Command{
		Use: "serve",
		Run: func(cmd *cobra.Command, args []string) {
			configVal, _ := cmd.Flags().GetString("config")
			daemon.Serve(configVal)
		},
	}

	return serveCmd
}
