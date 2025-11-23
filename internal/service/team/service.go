package team

import (
	"context"

	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
)

type Repository interface {
	Insert(ctx context.Context, team model.Team) error
	GetByName(ctx context.Context, name string) (*model.Team, error)
}

type service struct {
	repo Repository
}

func New(repo Repository) *service {
	return &service{
		repo: repo,
	}
}

func (s *service) Create(ctx context.Context, team model.Team) error {
	return s.repo.Insert(ctx, team)
}

func (s *service) Get(ctx context.Context, name string) (*model.Team, error) {
	return s.repo.GetByName(ctx, name)
}
