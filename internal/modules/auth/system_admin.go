package auth

import (
	"context"
	"errors"
	"strings"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/go-ozzo/ozzo-validation/is"
	"github.com/your-org/go-boilerplate/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// ErrEmailTaken is returned when a user with the email already exists.
var ErrEmailTaken = errors.New("a user with this email already exists")

// SystemAdminStore is the part of the user repository that creating a system admin needs.
type SystemAdminStore interface {
	FindByEmail(ctx context.Context, email string) (model.User, error)
	Create(ctx context.Context, user model.User) (model.User, error)
}

// CreateSystemAdmin creates a users row with type = system_admin. It backs
// `./myapp admin create` and refuses a second account with the same email.
func CreateSystemAdmin(ctx context.Context, store SystemAdminStore, name, email, password string) (model.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	name = strings.TrimSpace(name)
	if name == "" {
		name = "System admin"
	}

	if err := (validation.Errors{
		"email":    validation.Validate(email, validation.Required, is.Email),
		"password": validation.Validate(password, validation.Required, validation.Length(8, 72)),
	}).Filter(); err != nil {
		return model.User{}, err
	}

	if _, err := store.FindByEmail(ctx, email); err == nil {
		return model.User{}, ErrEmailTaken
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return model.User{}, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return model.User{}, err
	}
	hashStr := string(hash)

	user, err := store.Create(ctx, model.User{
		Name:     &name,
		Email:    &email,
		Password: &hashStr,
		Type:     model.UserTypeSystemAdmin,
	})
	if err != nil {
		// users.email is UNIQUE: another process (e.g. a second pod running
		// the seed) may have created the account since the check above
		if _, findErr := store.FindByEmail(ctx, email); findErr == nil {
			return model.User{}, ErrEmailTaken
		}
		return model.User{}, err
	}
	return user, nil
}

// EnsureSystemAdmin creates the system admin unless a user with the email
// already exists, in which case that user is returned with created = false.
// An existing account is never changed: no password reset, no change of type.
// It backs `./myapp seed`, so it is safe to run on every deploy.
func EnsureSystemAdmin(ctx context.Context, store SystemAdminStore, name, email, password string) (user model.User, created bool, err error) {
	user, err = CreateSystemAdmin(ctx, store, name, email, password)
	if err == nil {
		return user, true, nil
	}
	if !errors.Is(err, ErrEmailTaken) {
		return model.User{}, false, err
	}
	user, err = store.FindByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return model.User{}, false, err
	}
	return user, false, nil
}
