package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/your-org/go-boilerplate/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type memUsers struct {
	byEmail map[string]model.User
	findErr error
}

func (m *memUsers) FindByEmail(_ context.Context, email string) (model.User, error) {
	if m.findErr != nil {
		return model.User{}, m.findErr
	}
	u, ok := m.byEmail[email]
	if !ok {
		return model.User{}, gorm.ErrRecordNotFound
	}
	return u, nil
}

func (m *memUsers) Create(_ context.Context, u model.User) (model.User, error) {
	m.byEmail[*u.Email] = u
	return u, nil
}

func TestCreateSystemAdmin(t *testing.T) {
	store := &memUsers{byEmail: map[string]model.User{}}
	ctx := context.Background()

	u, err := CreateSystemAdmin(ctx, store, "", "  Ops@Example.com ", "a-strong-pass")
	if err != nil {
		t.Fatal(err)
	}
	if u.Type != model.UserTypeSystemAdmin || *u.Email != "ops@example.com" || *u.Name != "System admin" {
		t.Fatalf("unexpected user: type=%s email=%s name=%s", u.Type, *u.Email, *u.Name)
	}
	if bcrypt.CompareHashAndPassword([]byte(*u.Password), []byte("a-strong-pass")) != nil {
		t.Fatal("password not hashed with bcrypt")
	}

	if _, err := CreateSystemAdmin(ctx, store, "x", "ops@example.com", "another-pass"); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("second account with the same email: got %v", err)
	}
}

func TestCreateSystemAdminValidates(t *testing.T) {
	store := &memUsers{byEmail: map[string]model.User{}}
	for _, c := range []struct{ email, password string }{
		{"not-an-email", "a-strong-pass"},
		{"", "a-strong-pass"},
		{"ops@example.com", "short"},
	} {
		if _, err := CreateSystemAdmin(context.Background(), store, "", c.email, c.password); err == nil {
			t.Errorf("email=%q password=%q: expected a validation error", c.email, c.password)
		}
	}
	if len(store.byEmail) != 0 {
		t.Fatal("nothing should be created")
	}
}

func TestCreateSystemAdminPassesDatabaseErrors(t *testing.T) {
	boom := errors.New("connection refused")
	store := &memUsers{byEmail: map[string]model.User{}, findErr: boom}
	if _, err := CreateSystemAdmin(context.Background(), store, "", "ops@example.com", "a-strong-pass"); !errors.Is(err, boom) {
		t.Fatalf("got %v", err)
	}
}

func TestEnsureSystemAdminIsIdempotent(t *testing.T) {
	store := &memUsers{byEmail: map[string]model.User{}}
	ctx := context.Background()

	first, created, err := EnsureSystemAdmin(ctx, store, "Ops", "ops@example.com", "a-strong-pass")
	if err != nil || !created {
		t.Fatalf("first run: created=%v err=%v", created, err)
	}

	// a second run, even with another password, keeps the existing account
	again, created, err := EnsureSystemAdmin(ctx, store, "Other", " OPS@example.com", "different-pass")
	if err != nil || created {
		t.Fatalf("second run: created=%v err=%v", created, err)
	}
	if *again.Password != *first.Password || *again.Name != "Ops" {
		t.Fatal("existing system admin was modified")
	}
}

func TestEnsureSystemAdminLeavesExistingUserAlone(t *testing.T) {
	email, name := "ops@example.com", "Regular"
	store := &memUsers{byEmail: map[string]model.User{
		email: {Email: &email, Name: &name, Type: model.UserTypeUser},
	}}
	u, created, err := EnsureSystemAdmin(context.Background(), store, "", email, "a-strong-pass")
	if err != nil || created {
		t.Fatalf("created=%v err=%v", created, err)
	}
	if u.Type != model.UserTypeUser || store.byEmail[email].Type != model.UserTypeUser {
		t.Fatal("existing user must not be promoted")
	}
}

func TestEnsureSystemAdminValidatesAndPropagatesErrors(t *testing.T) {
	store := &memUsers{byEmail: map[string]model.User{}}
	if _, _, err := EnsureSystemAdmin(context.Background(), store, "", "ops@example.com", "short"); err == nil {
		t.Fatal("short password accepted")
	}
	store.findErr = errors.New("db down")
	if _, _, err := EnsureSystemAdmin(context.Background(), store, "", "ops@example.com", "a-strong-pass"); err == nil {
		t.Fatal("db error swallowed")
	}
}

// racingUsers simulates another pod creating the same email between our
// existence check and our insert (users.email is UNIQUE).
type racingUsers struct {
	memUsers
	raced bool
}

func (r *racingUsers) Create(_ context.Context, u model.User) (model.User, error) {
	if !r.raced {
		r.raced = true
		other := "Other pod"
		r.byEmail[*u.Email] = model.User{Email: u.Email, Name: &other, Type: model.UserTypeSystemAdmin}
		return model.User{}, errors.New(`duplicate key value violates unique constraint "users_email_key"`)
	}
	return r.memUsers.Create(context.Background(), u)
}

func TestEnsureSystemAdminConcurrentCreate(t *testing.T) {
	store := &racingUsers{memUsers: memUsers{byEmail: map[string]model.User{}}}
	u, created, err := EnsureSystemAdmin(context.Background(), store, "", "ops@example.com", "a-strong-pass")
	if err != nil || created || *u.Name != "Other pod" {
		t.Fatalf("created=%v err=%v", created, err)
	}
}
