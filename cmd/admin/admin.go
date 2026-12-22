package admin

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"github.com/your-org/go-boilerplate/internal/config"
	"github.com/your-org/go-boilerplate/internal/modules/auth"
	"github.com/your-org/go-boilerplate/internal/repository"
	"github.com/your-org/go-boilerplate/pkg/ORM"
)

var (
	adminEmail    string
	adminPassword string
	adminName     string
)

// AdminCmd groups the system admin commands.
var AdminCmd = &cobra.Command{
	Use:   "admin",
	Short: "Manage system admins",
}

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a system admin (run once, e.g. with kubectl exec)",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.NewConfig()
		if err != nil {
			return err
		}
		db, err := ORM.Init(cfg)
		if err != nil {
			return err
		}

		ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
		defer cancel()

		user, err := auth.CreateSystemAdmin(ctx, repository.NewUserRepository(db), adminName, adminEmail, adminPassword)
		if err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Created system admin %s (%s)\n", *user.Email, user.ID)
		return nil
	},
}

func init() {
	createCmd.Flags().StringVar(&adminEmail, "email", "", "Login email (required)")
	createCmd.Flags().StringVar(&adminPassword, "password", "", "Password, at least 8 characters (required)")
	createCmd.Flags().StringVar(&adminName, "name", "", "Display name")
	_ = createCmd.MarkFlagRequired("email")
	_ = createCmd.MarkFlagRequired("password")
	AdminCmd.AddCommand(createCmd)
}
