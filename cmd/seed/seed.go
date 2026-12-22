package seed

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/spf13/cobra"
	"github.com/your-org/go-boilerplate/internal/config"
	"github.com/your-org/go-boilerplate/internal/model"
	"github.com/your-org/go-boilerplate/internal/modules/auth"
	"github.com/your-org/go-boilerplate/internal/repository"
	"github.com/your-org/go-boilerplate/pkg/ORM"
)

// SeedCmd creates the data the app needs to be usable. Every step is
// idempotent, so it can run on each deploy (e.g. after `migrate up`).
var SeedCmd = &cobra.Command{
	Use:   "seed",
	Short: "Create the system admin from SYSTEM_ADMIN_* env vars if it does not exist",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.NewConfig()
		if err != nil {
			return err
		}
		if cfg.Seed.SystemAdminEmail == "" || cfg.Seed.SystemAdminPassword == "" {
			fmt.Fprintln(cmd.OutOrStdout(), "seed: SYSTEM_ADMIN_EMAIL or SYSTEM_ADMIN_PASSWORD not set, skipping system admin")
			return nil
		}

		db, err := ORM.Init(cfg)
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
		defer cancel()

		return seedSystemAdmin(ctx, cmd.OutOrStdout(), repository.NewUserRepository(db), cfg.Seed)
	},
}

func seedSystemAdmin(ctx context.Context, out io.Writer, store auth.SystemAdminStore, c config.SeedConfig) error {
	user, created, err := auth.EnsureSystemAdmin(ctx, store, c.SystemAdminName, c.SystemAdminEmail, c.SystemAdminPassword)
	if err != nil {
		return fmt.Errorf("seed system admin: %w", err)
	}
	switch {
	case created:
		fmt.Fprintf(out, "seed: created system admin %s (%s)\n", *user.Email, user.ID)
	case user.Type != model.UserTypeSystemAdmin:
		// never promote an existing account automatically
		fmt.Fprintf(out, "seed: WARNING %s already exists as a %q user, not a system admin; left unchanged\n", *user.Email, user.Type)
	default:
		fmt.Fprintf(out, "seed: system admin %s already exists, nothing to do\n", *user.Email)
	}
	return nil
}
