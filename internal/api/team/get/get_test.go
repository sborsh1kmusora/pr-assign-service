package get

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	"github.com/sborsh1kmusora/pr-assign-service/internal/api/team/mocks"
	appError "github.com/sborsh1kmusora/pr-assign-service/internal/errors"
	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
)

func TestGetTeamHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGetter := mocks.NewMockTeamGetter(ctrl)
	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	tests := []struct {
		name         string
		query        string
		mock         func()
		wantStatus   int
		wantResponse any
	}{
		{
			name:  "success get team",
			query: "?team_name=Dev",
			mock: func() {
				mockGetter.EXPECT().
					Get(ctx, "Dev").
					Return(&model.Team{
						Name: "Dev",
						Members: []model.TeamMember{
							{UserID: "1", Username: "Alice", IsActive: true},
							{UserID: "2", Username: "Bob", IsActive: false},
						},
					}, nil)
			},
			wantStatus: http.StatusOK,
			wantResponse: &model.Team{
				Name: "Dev",
				Members: []model.TeamMember{
					{UserID: "1", Username: "Alice", IsActive: true},
					{UserID: "2", Username: "Bob", IsActive: false},
				},
			},
		},
		{
			name:         "missing team_name",
			query:        "",
			mock:         func() {},
			wantStatus:   http.StatusBadRequest,
			wantResponse: appError.NewErrorResponse("BAD_REQUEST", "team_name is required"),
		},
		{
			name:  "team not found",
			query: "?team_name=Unknown",
			mock: func() {
				mockGetter.EXPECT().
					Get(ctx, "Unknown").
					Return(nil, appError.ErrTeamNotFound)
			},
			wantStatus:   http.StatusNotFound,
			wantResponse: appError.NewErrorResponse("NOT_FOUND", "team not found"),
		},
		{
			name:  "internal error",
			query: "?team_name=Dev",
			mock: func() {
				mockGetter.EXPECT().
					Get(ctx, "Dev").
					Return(nil, errors.New("db error"))
			},
			wantStatus:   http.StatusInternalServerError,
			wantResponse: appError.NewErrorResponse("INTERNAL", "internal server error"),
		},
	}

	handlerFn := New(ctx, log, mockGetter)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/team"+tt.query, nil)

			handlerFn(c)

			require.Equal(t, tt.wantStatus, w.Code)

			if tt.wantStatus == http.StatusOK {
				var actual model.Team
				err := json.Unmarshal(w.Body.Bytes(), &actual)

				require.NoError(t, err)
				require.Equal(t, tt.wantResponse, &actual)
			} else {
				var actual model.ErrorResponse
				err := json.Unmarshal(w.Body.Bytes(), &actual)

				require.NoError(t, err)

				expected := tt.wantResponse.(model.ErrorResponse)
				require.Equal(t, expected, actual)
			}
		})
	}
}
