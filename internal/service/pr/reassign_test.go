package pr

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	appError "github.com/sborsh1kmusora/pr-assign-service/internal/errors"
	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
	"github.com/sborsh1kmusora/pr-assign-service/internal/service/mocks"
)

func TestServiceReassign(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPRRepo := mocks.NewMockRepository(ctrl)
	mockUserRepo := mocks.NewMockUserRepository(ctrl)
	mockTeamRepo := mocks.NewMockTeamRepository(ctrl)

	s := &service{
		prRepo:   mockPRRepo,
		userRepo: mockUserRepo,
		teamRepo: mockTeamRepo,
	}

	tests := []struct {
		name       string
		pr         *model.PullRequest
		oldUser    *model.User
		candidates []string
		prID       string
		oldUserID  string
		wantPR     *model.PullRequest
		wantNew    string
		wantErr    error
		setupMocks func()
	}{
		{
			name:      "success reassignment",
			prID:      "123",
			oldUserID: "10",
			pr: &model.PullRequest{
				ID:                "123",
				AssignedReviewers: []string{"10"},
				Status:            PullRequestStatusOpen,
			},
			oldUser: &model.User{
				ID:       "10",
				TeamName: "Dev",
			},
			candidates: []string{"20"},
			wantPR: &model.PullRequest{
				ID:                "123",
				AssignedReviewers: []string{"20"}, // rand.Intn=0 => выбираем первого кандидата
				Status:            PullRequestStatusOpen,
			},
			wantNew: "20",
			wantErr: nil,
			setupMocks: func() {
				mockPRRepo.EXPECT().GetByID(ctx, "123").Return(&model.PullRequest{
					ID:                "123",
					AssignedReviewers: []string{"10"},
					Status:            PullRequestStatusOpen,
				}, nil)
				mockUserRepo.EXPECT().GetByID(ctx, "10").Return(&model.User{
					ID:       "10",
					TeamName: "Dev",
				}, nil)
				mockUserRepo.EXPECT().FindActiveTeammates(ctx, "Dev", "10").Return([]string{"20"}, nil)
				mockPRRepo.EXPECT().UpdateReviewer(ctx, "123", "10", "20").Return(nil)
				mockPRRepo.EXPECT().GetByID(ctx, "123").Return(&model.PullRequest{
					ID:                "123",
					AssignedReviewers: []string{"20"},
					Status:            PullRequestStatusOpen,
				}, nil)
			},
		},
		{
			name:      "PR merged",
			prID:      "234",
			oldUserID: "10",
			wantPR:    nil,
			wantNew:   "",
			wantErr:   appError.ErrPRMerged,
			setupMocks: func() {
				mockPRRepo.EXPECT().GetByID(ctx, "234").Return(&model.PullRequest{
					ID:     "234",
					Status: PullRequestStatusMerged,
				}, nil)
			},
		},
		{
			name:      "PR not assigned",
			prID:      "345",
			oldUserID: "10",
			wantPR:    nil,
			wantNew:   "",
			wantErr:   appError.ErrNotAssigned,
			setupMocks: func() {
				mockPRRepo.EXPECT().GetByID(ctx, "345").Return(&model.PullRequest{
					ID:                "345",
					AssignedReviewers: []string{"20"},
					Status:            PullRequestStatusOpen,
				}, nil)

				mockUserRepo.EXPECT().GetByID(ctx, "10").Return(&model.User{
					ID:       "10",
					TeamName: "Dev",
				}, nil)

				mockUserRepo.EXPECT().FindActiveTeammates(ctx, "Dev", "10").Return([]string{"30"}, nil)
			},
		},
		{
			name:      "no candidates",
			prID:      "456",
			oldUserID: "10",
			wantPR:    nil,
			wantNew:   "",
			wantErr:   appError.ErrNoCandidate,
			setupMocks: func() {
				mockPRRepo.EXPECT().GetByID(ctx, "456").Return(&model.PullRequest{
					ID:                "456",
					AssignedReviewers: []string{"10"},
					Status:            PullRequestStatusOpen,
				}, nil)
				mockUserRepo.EXPECT().GetByID(ctx, "10").Return(&model.User{
					ID:       "10",
					TeamName: "Dev",
				}, nil)
				mockUserRepo.EXPECT().FindActiveTeammates(ctx, "Dev", "10").Return([]string{}, nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMocks()
			pr, newReviewer, err := s.Reassign(ctx, tt.prID, tt.oldUserID)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.wantNew, newReviewer)
			require.Equal(t, tt.wantPR.AssignedReviewers, pr.AssignedReviewers)
		})
	}
}
