package pr

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	appError "github.com/sborsh1kmusora/pr-assign-service/internal/errors"
	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
	"github.com/sborsh1kmusora/pr-assign-service/internal/service/mocks"
)

func TestServiceCreate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()

	mockPRRepo := mocks.NewMockRepository(ctrl)
	mockUserRepo := mocks.NewMockUserRepository(ctrl)
	mockTeamRepo := mocks.NewMockTeamRepository(ctrl)

	s := New(mockPRRepo, mockUserRepo, mockTeamRepo)

	author := &model.User{
		ID:       "author1",
		TeamName: "Dev",
	}

	tests := []struct {
		name        string
		prID        string
		prName      string
		authorID    string
		mock        func()
		wantErr     error
		expectPRLen int
	}{
		{
			name:     "success",
			prID:     "123",
			prName:   "Fix bug",
			authorID: "author1",
			mock: func() {
				mockPRRepo.EXPECT().Exists(ctx, "123").Return(false, nil)
				mockUserRepo.EXPECT().GetByID(ctx, "author1").Return(author, nil)
				mockTeamRepo.EXPECT().Exists(ctx, "Dev").Return(true, nil)
				mockUserRepo.EXPECT().FindActiveTeammates(ctx, "Dev", "author1").Return([]string{"u1", "u2"}, nil)
				mockPRRepo.EXPECT().Insert(ctx, gomock.Any()).Return(nil)
			},
			wantErr:     nil,
			expectPRLen: 2,
		},
		{
			name:     "PR exists",
			prID:     "123",
			prName:   "Fix bug",
			authorID: "author1",
			mock: func() {
				mockPRRepo.EXPECT().Exists(ctx, "123").Return(true, nil)
			},
			wantErr: appError.ErrPRExists,
		},
		{
			name:     "user not found",
			prID:     "123",
			prName:   "Fix bug",
			authorID: "author1",
			mock: func() {
				mockPRRepo.EXPECT().Exists(ctx, "123").Return(false, nil)
				mockUserRepo.EXPECT().GetByID(ctx, "author1").Return(nil, nil)
			},
			wantErr: appError.ErrUserNotFound,
		},
		{
			name:     "team not found",
			prID:     "123",
			prName:   "Fix bug",
			authorID: "author1",
			mock: func() {
				mockPRRepo.EXPECT().Exists(ctx, "123").Return(false, nil)
				mockUserRepo.EXPECT().GetByID(ctx, "author1").Return(author, nil)
				mockTeamRepo.EXPECT().Exists(ctx, "Dev").Return(false, nil)
			},
			wantErr: appError.ErrTeamNotFound,
		},
		{
			name:     "repository error",
			prID:     "123",
			prName:   "Fix bug",
			authorID: "author1",
			mock: func() {
				mockPRRepo.EXPECT().Exists(ctx, "123").Return(false, errors.New("db error"))
			},
			wantErr: errors.New("db error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.mock != nil {
				tt.mock()
			}

			pr, err := s.Create(ctx, tt.prID, tt.prName, tt.authorID)

			if tt.wantErr != nil {
				require.Equal(t, tt.wantErr, err)
				require.Nil(t, pr)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.prID, pr.ID)
			require.Equal(t, tt.prName, pr.Name)
			require.Equal(t, author.ID, pr.AuthorID)
			require.Equal(t, "OPEN", pr.Status)
			require.Len(t, pr.AssignedReviewers, tt.expectPRLen)
			require.WithinDuration(t, time.Now(), pr.CreatedAt, time.Second)
		})
	}
}
