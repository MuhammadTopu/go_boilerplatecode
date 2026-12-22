package seed

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/your-org/go-boilerplate/internal/config"
	"github.com/your-org/go-boilerplate/internal/model"
	"gorm.io/gorm"
)

type memUsers map[string]model.User

func (m memUsers) FindByEmail(_ context.Context, email string) (model.User, error) {
	if u, ok := m[email]; ok {
		return u, nil
	}
	return model.User{}, gorm.ErrRecordNotFound
}

func (m memUsers) Create(_ context.Context, u model.User) (model.User, error) {
	m[*u.Email] = u
	return u, nil
}

func TestSeedSystemAdmin(t *testing.T) {
	store := memUsers{}
	c := config.SeedConfig{SystemAdminEmail: "ops@example.com", SystemAdminPassword: "a-strong-pass"}
	var out bytes.Buffer

	if err := seedSystemAdmin(context.Background(), &out, store, c); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "created system admin ops@example.com") {
		t.Fatalf("first run output: %q", out.String())
	}

	out.Reset()
	if err := seedSystemAdmin(context.Background(), &out, store, c); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "already exists, nothing to do") || len(store) != 1 {
		t.Fatalf("second run output: %q", out.String())
	}
}

func TestSeedWarnsOnNonAdminUser(t *testing.T) {
	email := "ops@example.com"
	store := memUsers{email: {Email: &email, Type: model.UserTypeUser}}
	var out bytes.Buffer
	err := seedSystemAdmin(context.Background(), &out, store, config.SeedConfig{SystemAdminEmail: email, SystemAdminPassword: "a-strong-pass"})
	if err != nil || !strings.Contains(out.String(), "WARNING") || store[email].Type != model.UserTypeUser {
		t.Fatalf("err=%v out=%q", err, out.String())
	}
}

func TestSeedFailsOnInvalidConfig(t *testing.T) {
	var out bytes.Buffer
	err := seedSystemAdmin(context.Background(), &out, memUsers{}, config.SeedConfig{SystemAdminEmail: "nope", SystemAdminPassword: "a-strong-pass"})
	if err == nil {
		t.Fatal("invalid email accepted")
	}
}

func TestSeedSkipsWithoutEnv(t *testing.T) {
	t.Setenv("KUBERNETES_SERVICE_HOST", "x") // don't load a local .env
	t.Setenv("SYSTEM_ADMIN_EMAIL", "")
	t.Setenv("SYSTEM_ADMIN_PASSWORD", "")
	var out bytes.Buffer
	SeedCmd.SetOut(&out)
	SeedCmd.SetArgs(nil)
	if err := SeedCmd.RunE(SeedCmd, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "skipping system admin") {
		t.Fatalf("output: %q", out.String())
	}
}
