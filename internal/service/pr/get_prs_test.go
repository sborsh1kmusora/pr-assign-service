package pr

import (
	"context"
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
	"github.com/sborsh1kmusora/pr-assign-service/internal/service/mocks"
)

func TestServiceGetReviewPRs(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	mockPRRepo := mocks.NewMockRepository(ctrl)
	s := New(mockPRRepo, nil, nil) // передаем nil для UserRepo и TeamRepo

	tests := []struct {
		name    string
		userID  string
		mock    func()
		wantPRs []model.PullRequestShort
		wantErr error
	}{
		{
			name:   "success",
			userID: "user1",
			mock: func() {
				mockPRRepo.EXPECT().
					GetReviewPRs(ctx, "user1").
					Return([]model.PullRequestShort{
						{ID: "123", Name: "Fix bug", AuthorID: "author1", Status: "open"},
						{ID: "456", Name: "Add feature", AuthorID: "author2", Status: "open"},
					}, nil)
			},
			wantPRs: []model.PullRequestShort{
				{ID: "123", Name: "Fix bug", AuthorID: "author1", Status: "open"},
				{ID: "456", Name: "Add feature", AuthorID: "author2", Status: "open"},
			},
			wantErr: nil,
		},
		{
			name:   "repository error",
			userID: "user1",
			mock: func() {
				mockPRRepo.EXPECT().
					GetReviewPRs(ctx, "user1").
					Return(nil, errors.New("db error"))
			},
			wantPRs: nil,
			wantErr: errors.New("db error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.mock != nil {
				tt.mock()
			}

			prs, err := s.GetReviewPRs(ctx, tt.userID)
			if tt.wantErr != nil {
				require.Equal(t, tt.wantErr.Error(), err.Error())
				require.Nil(t, prs)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.wantPRs, prs)
		})
	}
}
