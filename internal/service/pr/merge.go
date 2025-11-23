package pr

import (
	"context"

	appError "github.com/sborsh1kmusora/pr-assign-service/internal/errors"
	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
)

func (s *service) Merge(ctx context.Context, prID string) (*model.PullRequest, error) {
	exists, err := s.prRepo.Exists(ctx, prID)
	if err != nil {
		return nil, err
	}

	if !exists {
		return nil, appError.ErrPRNotFound
	}

	if err := s.prRepo.SetMerged(ctx, prID); err != nil {
		return nil, err
	}

	pr, err := s.prRepo.GetByID(ctx, prID)
	if err != nil {
		return nil, err
	}

	return pr, nil
}
