package services

import (
	"context"
	"errors"

	"fuga-backend/internal/models"
	"fuga-backend/internal/repository"

	"github.com/google/uuid"
)

// UserService holds the business rules about users.
type UserService struct {
	users *repository.UserRepository
}

func NewUserService(users *repository.UserRepository) *UserService {
	return &UserService{users: users}
}

// GetByID returns one user.
func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	user, err := s.users.FindByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrUserNotFound
	}
	return user, err
}
