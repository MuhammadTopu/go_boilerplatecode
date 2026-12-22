package migrate

import (
	"github.com/spf13/cobra"
	"github.com/your-org/go-boilerplate/internal/config"
)

var (
	dbURL string
	dir   string
)

var MigrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Database migration management using goose",
	// read the config only when a migrate command runs, not at program start
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.NewConfig()
		if err != nil {
			return err
		}
		dbURL = cfg.Database.DatabaseURL
		return nil
	},
}

func init() {
	MigrateCmd.PersistentFlags().StringVar(&dir, "dir", "migrations", "Directory containing migration files")

	// Register subcommands
	MigrateCmd.AddCommand(upCmd)
	MigrateCmd.AddCommand(downCmd)
	MigrateCmd.AddCommand(statusCmd)
	MigrateCmd.AddCommand(createCmd)
	MigrateCmd.AddCommand(resetCmd)
}
