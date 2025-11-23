package pr

import (
	"context"

	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
)

const (
	PullRequestStatusOpen   = "OPEN"
	PullRequestStatusMerged = "MERGED"

	maxCountOfReviewers = 2
)

//go:generate mockgen -source=service.go -destination=../mocks/mock_repository.go -package=mocks
type Repository interface {
	Exists(ctx context.Context, prID string) (bool, error)
	Insert(ctx context.Context, pr model.PullRequest) error
	SetMerged(ctx context.Context, prID string) error
	GetByID(ctx context.Context, prID string) (*model.PullRequest, error)
	UpdateReviewer(ctx context.Context, prID, oldUserID, newReviewer string) error
	GetReviewPRs(ctx context.Context, userID string) ([]model.PullRequestShort, error)
}

type UserRepository interface {
	GetByID(ctx context.Context, authorID string) (*model.User, error)
	FindActiveTeammates(ctx context.Context, team, authorID string) ([]string, error)
}

type TeamRepository interface {
	Exists(ctx context.Context, teamName string) (bool, error)
}

type service struct {
	prRepo   Repository
	userRepo UserRepository
	teamRepo TeamRepository
}

func New(
	prRepository Repository,
	userRepository UserRepository,
	teamRepository TeamRepository,
) *service {
	return &service{
		prRepo:   prRepository,
		userRepo: userRepository,
		teamRepo: teamRepository,
	}
}
