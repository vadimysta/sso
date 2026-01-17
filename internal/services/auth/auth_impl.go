package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/vadimysta/sso/internal/lib/hash"
	"github.com/vadimysta/sso/internal/lib/jwt"
	"github.com/vadimysta/sso/internal/lib/logger/sl"
	"github.com/vadimysta/sso/internal/storage"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidEmail       = errors.New("invalid email")
	ErrInvalidPassword    = errors.New("invalid password")
	ErrInvalidUserID      = errors.New("invalid user ID")
	ErrInvalidToken       = errors.New("invalid token")
	ErrUserExists         = errors.New("user already exists")
	ErrAppNotFound        = errors.New("app not found")
)

type AuthService struct {
	log       *slog.Logger
	storage   storage.Storage
	tokenTTL  time.Duration
	validator *validator.Validate
}

// New creates a new instance of AuthService.
func New(log *slog.Logger, storage storage.Storage, tokenTTL time.Duration) *AuthService {
	return &AuthService{
		log:       log,
		storage:   storage,
		tokenTTL:  tokenTTL,
		validator: validator.New(),
	}
}

// Login implements the auth.Auth interface.
func (s *AuthService) Login(ctx context.Context, email string, password string, appID int) (token string, err error) {
	const op = "auth.AuthService.Login"
	log := s.log.With("op", op, "email", email)

	if err := s.validator.Var(email, "required,email"); err != nil {
		return "", ErrInvalidEmail
	}
	if err := s.validator.Var(password, "required,min=8"); err != nil {
		return "", ErrInvalidPassword
	}

	user, err := s.storage.User(ctx, email)
	if err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			log.Warn("user not found", "email", email)
			return "", fmt.Errorf("%s: %w", op, ErrInvalidCredentials)
		}
		log.Error("failed to get user", sl.Err(err))
		return "", fmt.Errorf("%s: %w", op, err)
	}

	match, err := hash.ComparePasswordAndHash(password, user.PassHash)
	if err != nil {
		log.Error("failed to compare password and hash", sl.Err(err))
		return "", fmt.Errorf("%s: %w", op, err)
	}
	if !match {
		log.Warn("invalid credentials", "email", email)
		return "", fmt.Errorf("%s: %w", op, ErrInvalidCredentials)
	}

	log.Info("user logged in successfully", slog.Int64("user_id", user.ID))

	token, err = jwt.NewToken(user, s.tokenTTL)
	if err != nil {
		log.Error("failed to generate token", sl.Err(err))
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return token, nil
}

// Register implements the auth.Auth interface.
func (s *AuthService) Register(ctx context.Context, email string, password string) (userID int64, err error) {
	const op = "auth.AuthService.Register"
	log := s.log.With("op", op, "email", email)

	if err := s.validator.Var(email, "required,email"); err != nil {
		return 0, ErrInvalidEmail
	}
	if err := s.validator.Var(password, "required,min=8"); err != nil {
		return 0, ErrInvalidPassword
	}

	passHash, err := hash.GenerateHash(password, hash.DefaultParams)
	if err != nil {
		log.Error("failed to generate password hash", sl.Err(err))
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	userID, err = s.storage.SaveUser(ctx, email, passHash)
	if err != nil {
		if errors.Is(err, storage.ErrUserExists) {
			log.Warn("user already exists", "email", email)
			return 0, fmt.Errorf("%s: %w", op, ErrUserExists)
		}
		log.Error("failed to save user", sl.Err(err))
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("user registered successfully", slog.Int64("user_id", userID))

	return userID, nil
}

// IsAdmin implements the auth.Auth interface.
func (s *AuthService) IsAdmin(ctx context.Context, userID int64) (isAdmin bool, err error) {
	const op = "auth.AuthService.IsAdmin"
	log := s.log.With("op", op, "user_id", userID)

	if err := s.validator.Var(userID, "required,gt=0"); err != nil {
		return false, ErrInvalidUserID
	}

	isAdmin, err = s.storage.IsAdmin(ctx, userID)
	if err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			log.Warn("user not found", "user_id", userID)
			return false, fmt.Errorf("%s: %w", op, ErrInvalidUserID)
		}
		log.Error("failed to check admin status", sl.Err(err))
		return false, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("checked IsAdmin", "user_id", userID, "is_admin", isAdmin)
	return isAdmin, nil
}

// Logout implements the auth.Auth interface.
func (s *AuthService) Logout(ctx context.Context, token string) (err error) {
	const op = "auth.AuthService.Logout"
	log := s.log.With("op", op)

	if err := s.validator.Var(token, "required"); err != nil {
		return ErrInvalidToken
	}

	// For now, we'll just log the logout event.
	log.Info("user logged out (no-op for stateless JWT)")

	return nil
}
