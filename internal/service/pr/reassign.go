package pr

import (
	"context"
	"math/rand/v2"

	appError "github.com/sborsh1kmusora/pr-assign-service/internal/errors"
	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
)

func (s *service) Reassign(ctx context.Context, prID, oldUserID string) (*model.PullRequest, string, error) {
	pr, err := s.prRepo.GetByID(ctx, prID)
	if err != nil {
		return nil, "", err
	}

	if pr.Status == PullRequestStatusMerged {
		return nil, "", appError.ErrPRMerged
	}

	oldReviewer, err := s.userRepo.GetByID(ctx, oldUserID)
	if err != nil {
		return nil, "", err
	}

	candidates, err := s.userRepo.FindActiveTeammates(ctx, oldReviewer.TeamName, oldUserID)
	if err != nil {
		return nil, "", err
	}

	if len(candidates) == 0 {
		return nil, "", appError.ErrNoCandidate
	}

	found := false
	for _, r := range pr.AssignedReviewers {
		if r == oldUserID {
			found = true
			break
		}
	}
	if !found {
		return nil, "", appError.ErrNotAssigned
	}

	idx := rand.IntN(len(candidates))
	newReviewer := candidates[idx]

	if err = s.prRepo.UpdateReviewer(ctx, prID, oldUserID, newReviewer); err != nil {
		return nil, "", err
	}

	updatedPR, err := s.prRepo.GetByID(ctx, prID)
	if err != nil {
		return nil, "", err
	}

	return updatedPR, newReviewer, nil
}
