package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/hibiken/asynq"
	"github.com/your-org/go-boilerplate/internal/apperr"
	"github.com/your-org/go-boilerplate/internal/config"
	"github.com/your-org/go-boilerplate/internal/model"
	authtask "github.com/your-org/go-boilerplate/internal/modules/auth/task"
	"github.com/your-org/go-boilerplate/internal/repository"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	bcryptCost = 12
	tokenTTL   = 24 * time.Hour
)

// ErrInvalidCredentials hides whether the email or the password was wrong.
var ErrInvalidCredentials = apperr.Unauthorized("Invalid credentials")

type AuthService struct {
	logger      *zap.Logger
	userRepo    *repository.UserRepository
	config      *config.Config
	asynqClient *asynq.Client
}

func NewAuthService(
	logger *zap.Logger,
	userRepo *repository.UserRepository,
	config *config.Config,
	asynqClient *asynq.Client,
) *AuthService {
	return &AuthService{
		logger:      logger,
		userRepo:    userRepo,
		config:      config,
		asynqClient: asynqClient,
	}
}

// Register creates a regular user and queues the welcome job.
func (s *AuthService) Register(ctx context.Context, req RegisterRequest) (model.User, error) {
	email := normalizeEmail(req.Email)
	name := strings.TrimSpace(req.Name)

	if _, err := s.userRepo.FindByEmail(ctx, email); err == nil {
		return model.User{}, apperr.Conflict("A user with this email already exists", nil)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return model.User{}, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcryptCost)
	if err != nil {
		return model.User{}, err
	}
	hashStr := string(hash)

	user, err := s.userRepo.Create(ctx, model.User{
		Name:     &name,
		Email:    &email,
		Password: &hashStr,
		Type:     model.UserTypeUser,
	})
	if err != nil {
		return model.User{}, err
	}

	// A failed enqueue must not fail the signup: the user exists by now.
	task, err := authtask.NewWelcomeTask(authtask.WelcomePayload{UserID: user.ID.String(), Email: email, Name: name})
	if err == nil {
		_, err = s.asynqClient.EnqueueContext(ctx, task, asynq.Queue("default"), asynq.MaxRetry(5), asynq.Timeout(30*time.Second))
	}
	if err != nil {
		s.logger.Error("enqueue_welcome_failed", zap.String("user_id", user.ID.String()), zap.Error(err))
	}

	return user, nil
}

// Login checks the credentials and returns a signed access token.
func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.userRepo.FindByEmail(ctx, normalizeEmail(email))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}
	// users created without a password (e.g. by an admin) cannot log in
	if user.Password == nil || bcrypt.CompareHashAndPassword([]byte(*user.Password), []byte(password)) != nil {
		return "", ErrInvalidCredentials
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":   user.ID.String(),
		"user_type": user.Type,
		"typ":       "access",
		"exp":       jwt.NewNumericDate(time.Now().Add(tokenTTL)),
	})
	return token.SignedString([]byte(s.config.Security.JWTSecret))
}

// Me returns the logged-in user.
func (s *AuthService) Me(ctx context.Context, userID string) (model.User, error) {
	return s.userRepo.FindByID(ctx, userID)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
