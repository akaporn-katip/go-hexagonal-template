package migrate

import (
	"{{cookiecutter.module_name}}/config"
	"{{cookiecutter.module_name}}/migrate"
	"github.com/spf13/cobra"
)

func NewMigrateCmd() *cobra.Command {
	var migrateCmd = &cobra.Command{
		Use: "migrate",
		RunE: func(cmd *cobra.Command, args []string) error {
			configVal, _ := cmd.Flags().GetString("config")
			cfg, _ := config.LoadWithPath(configVal)
			mt, err := migrate.NewMigrator(cfg.Database)
			if err != nil {
				return err
			}
			return mt.Up()
		},
	}

	return migrateCmd
}
