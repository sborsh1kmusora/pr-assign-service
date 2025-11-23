package pr

import (
	"context"
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	appError "github.com/sborsh1kmusora/pr-assign-service/internal/errors"
	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
	"github.com/sborsh1kmusora/pr-assign-service/internal/service/mocks"
)

func TestService_Merge(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	mockPRRepo := mocks.NewMockRepository(ctrl)
	s := New(mockPRRepo, nil, nil) // nil для UserRepo и TeamRepo

	tests := []struct {
		name    string
		prID    string
		mock    func()
		wantPR  *model.PullRequest
		wantErr error
	}{
		{
			name: "success merge",
			prID: "123",
			mock: func() {
				mockPRRepo.EXPECT().Exists(ctx, "123").Return(true, nil)
				mockPRRepo.EXPECT().SetMerged(ctx, "123").Return(nil)
				mockPRRepo.EXPECT().GetByID(ctx, "123").Return(&model.PullRequest{
					ID:       "123",
					Name:     "Fix bug",
					AuthorID: "10",
					Status:   "merged",
				}, nil)
			},
			wantPR: &model.PullRequest{
				ID:       "123",
				Name:     "Fix bug",
				AuthorID: "10",
				Status:   "merged",
			},
			wantErr: nil,
		},
		{
			name: "PR not found",
			prID: "456",
			mock: func() {
				mockPRRepo.EXPECT().Exists(ctx, "456").Return(false, nil)
			},
			wantPR:  nil,
			wantErr: appError.ErrPRNotFound,
		},
		{
			name: "Exists returns error",
			prID: "789",
			mock: func() {
				mockPRRepo.EXPECT().Exists(ctx, "789").Return(false, errors.New("db error"))
			},
			wantPR:  nil,
			wantErr: errors.New("db error"),
		},
		{
			name: "SetMerged returns error",
			prID: "101",
			mock: func() {
				mockPRRepo.EXPECT().Exists(ctx, "101").Return(true, nil)
				mockPRRepo.EXPECT().SetMerged(ctx, "101").Return(errors.New("update error"))
			},
			wantPR:  nil,
			wantErr: errors.New("update error"),
		},
		{
			name: "GetByID returns error",
			prID: "202",
			mock: func() {
				mockPRRepo.EXPECT().Exists(ctx, "202").Return(true, nil)
				mockPRRepo.EXPECT().SetMerged(ctx, "202").Return(nil)
				mockPRRepo.EXPECT().GetByID(ctx, "202").Return(nil, errors.New("get error"))
			},
			wantPR:  nil,
			wantErr: errors.New("get error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.mock != nil {
				tt.mock()
			}

			pr, err := s.Merge(ctx, tt.prID)

			if tt.wantErr != nil {
				require.EqualError(t, err, tt.wantErr.Error())
				require.Nil(t, pr)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.wantPR, pr)
		})
	}
}
