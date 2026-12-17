package services

import (
	"context"
	"crypto/subtle"
	"errors"
	"time"

	"fuga-backend/internal/auth"
	"fuga-backend/internal/models"
	"fuga-backend/internal/repository"
)

var (
	ErrInvalidRole  = errors.New("invalid_role")
	ErrUserNotFound = errors.New("user_not_found")
	ErrBadPassword  = errors.New("invalid_password")
)

// AuthResult is what a login returns.
type AuthResult struct {
	User                 *models.User
	AccessToken          string
	AccessTokenExpiresAt time.Time
}

// AuthService logs in the demo account of a role.
type AuthService struct {
	users    *repository.UserRepository
	tokens   *auth.TokenManager
	password string // shared demo password; empty turns the check off (development)
}

func NewAuthService(users *repository.UserRepository, tokens *auth.TokenManager, password string) *AuthService {
	return &AuthService{users: users, tokens: tokens, password: password}
}

// LoginAs returns a token for the demo account of role.
func (s *AuthService) LoginAs(ctx context.Context, role, password string) (*AuthResult, error) {
	if !models.IsValidRole(role) {
		return nil, ErrInvalidRole
	}
	if s.password != "" && subtle.ConstantTimeCompare([]byte(password), []byte(s.password)) != 1 {
		return nil, ErrBadPassword
	}
	user, err := s.users.FindFirstByRole(ctx, role)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	token, expiresAt, err := s.tokens.Generate(user.ID)
	if err != nil {
		return nil, err
	}
	return &AuthResult{User: user, AccessToken: token, AccessTokenExpiresAt: expiresAt}, nil
}
