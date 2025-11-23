package pr

import (
	"context"
	"math/rand/v2"
	"time"

	appError "github.com/sborsh1kmusora/pr-assign-service/internal/errors"
	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
)

func (s *service) Create(ctx context.Context, prID, prName, authorID string) (*model.PullRequest, error) {
	exists, err := s.prRepo.Exists(ctx, prID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, appError.ErrPRExists
	}

	author, err := s.userRepo.GetByID(ctx, authorID)
	if err != nil {
		return nil, err
	}
	if author == nil {
		return nil, appError.ErrUserNotFound
	}

	exists, err = s.teamRepo.Exists(ctx, author.TeamName)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, appError.ErrTeamNotFound
	}

	candidates, err := s.userRepo.FindActiveTeammates(ctx, author.TeamName, author.ID)
	if err != nil {
		return nil, err
	}

	rand.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	reviewers := []string{}
	if len(candidates) > 0 {
		reviewers = candidates
		if len(reviewers) > maxCountOfReviewers {
			reviewers = reviewers[:maxCountOfReviewers]
		}
	}

	pr := model.PullRequest{
		ID:                prID,
		Name:              prName,
		AuthorID:          author.ID,
		Status:            PullRequestStatusOpen,
		AssignedReviewers: reviewers,
		CreatedAt:         time.Now(),
	}

	if err := s.prRepo.Insert(ctx, pr); err != nil {
		return nil, err
	}

	return &pr, nil
}
