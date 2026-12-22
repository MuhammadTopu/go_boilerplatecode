package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/your-org/go-boilerplate/cmd/admin"
	"github.com/your-org/go-boilerplate/cmd/migrate"
	"github.com/your-org/go-boilerplate/cmd/seed"
	"github.com/your-org/go-boilerplate/cmd/server"
	"github.com/your-org/go-boilerplate/cmd/worker"
)

var verbose bool

var RootCmd = &cobra.Command{
	Use:   "app",
	Short: "API server, background worker and tooling for this service",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Use --help to see available commands.")
	},
}

func main() {
	RootCmd.AddCommand(server.ServerCmd)
	RootCmd.AddCommand(worker.WorkerCmd)
	RootCmd.AddCommand(migrate.MigrateCmd)
	RootCmd.AddCommand(admin.AdminCmd)
	RootCmd.AddCommand(seed.SeedCmd)
	RootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")

	if err := RootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
