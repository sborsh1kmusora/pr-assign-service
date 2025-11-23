package pr

import (
	"context"

	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
)

func (s *service) GetReviewPRs(ctx context.Context, userID string) ([]model.PullRequestShort, error) {
	return s.prRepo.GetReviewPRs(ctx, userID)
}
