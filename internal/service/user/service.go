package user

import (
	"context"

	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
)

type Repository interface {
	SetIsActive(ctx context.Context, userID string, isActive bool) (*model.User, error)
}

type service struct {
	repo Repository
}

func New(repo Repository) *service {
	return &service{
		repo: repo,
	}
}

func (s *service) SetIsActive(ctx context.Context, userID string, isActive bool) (*model.User, error) {
	return s.repo.SetIsActive(ctx, userID, isActive)
}
