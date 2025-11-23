package add

import (
	"bytes"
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

func TestCreateTeamHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCreator := mocks.NewMockTeamCreator(ctrl)
	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	tests := []struct {
		name         string
		body         string
		mock         func()
		wantStatus   int
		wantResponse any
	}{
		{
			name: "success create team",
			body: `{"team_name":"Dev","members":[{"user_id":"1","username":"Alice","is_active":true}]}`,
			mock: func() {
				mockCreator.EXPECT().
					Create(ctx, model.Team{
						Name: "Dev",
						Members: []model.TeamMember{
							{UserID: "1", Username: "Alice", IsActive: true},
						},
					}).Return(nil)
			},
			wantStatus: http.StatusCreated,
			wantResponse: model.Team{
				Name: "Dev",
				Members: []model.TeamMember{
					{UserID: "1", Username: "Alice", IsActive: true},
				},
			},
		},
		{
			name:         "empty body",
			body:         ``,
			mock:         func() {},
			wantStatus:   http.StatusBadRequest,
			wantResponse: appError.NewErrorResponse("BAD_REQUEST", "request body is empty"),
		},
		{
			name:         "invalid json",
			body:         `{"team_name":123}`,
			mock:         func() {},
			wantStatus:   http.StatusBadRequest,
			wantResponse: appError.NewErrorResponse("BAD_REQUEST", "invalid request body"),
		},
		{
			name: "team exists",
			body: `{"team_name":"Dev","members":[{"id":"1","name":"Alice"}]}`,
			mock: func() {
				mockCreator.EXPECT().
					Create(ctx, gomock.Any()).
					Return(appError.ErrTeamExists)
			},
			wantStatus:   http.StatusBadRequest,
			wantResponse: appError.NewErrorResponse("TEAM_EXISTS", "team already exists"),
		},
		{
			name: "internal error",
			body: `{"team_name":"Dev","members":[{"id":"1","name":"Alice"}]}`,
			mock: func() {
				mockCreator.EXPECT().
					Create(ctx, gomock.Any()).
					Return(errors.New("db error"))
			},
			wantStatus:   http.StatusInternalServerError,
			wantResponse: appError.NewErrorResponse("INTERNAL", "internal server error"),
		},
	}

	handlerFn := New(ctx, log, mockCreator)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(
				http.MethodPost,
				"/team/add",
				bytes.NewBuffer([]byte(tt.body)),
			)

			handlerFn(c)

			require.Equal(t, tt.wantStatus, w.Code)

			var actual any
			_ = json.Unmarshal(w.Body.Bytes(), &actual)

			expJSON, _ := json.Marshal(tt.wantResponse)
			var expected any
			_ = json.Unmarshal(expJSON, &expected)

			require.Equal(t, expected, actual)
		})
	}
}
