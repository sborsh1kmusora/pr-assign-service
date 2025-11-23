package create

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

	"github.com/sborsh1kmusora/pr-assign-service/internal/api/pr/mocks"
	appError "github.com/sborsh1kmusora/pr-assign-service/internal/errors"
	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
)

func TestCreatePRHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCreator := mocks.NewMockPrCreator(ctrl)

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
			name: "success",
			body: `{"pull_request_id":"123","pull_request_name":"Fix bug","author_id":"42"}`,
			mock: func() {
				mockCreator.EXPECT().
					Create(ctx, "123", "Fix bug", "42").
					Return(&model.PullRequest{
						ID:       "123",
						Name:     "Fix bug",
						AuthorID: "42",
					}, nil)
			},
			wantStatus: http.StatusCreated,
			wantResponse: model.PullRequest{
				ID:       "123",
				Name:     "Fix bug",
				AuthorID: "42",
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
			body:         `{"pull_request_id":123}`, // id должен быть строкой
			mock:         func() {},
			wantStatus:   http.StatusBadRequest,
			wantResponse: appError.NewErrorResponse("BAD_REQUEST", "invalid request body"),
		},
		{
			name: "PR exists",
			body: `{"pull_request_id":"123","pull_request_name":"Feature","author_id":"1"}`,
			mock: func() {
				mockCreator.EXPECT().
					Create(ctx, "123", "Feature", "1").
					Return(nil, appError.ErrPRExists)
			},
			wantStatus:   http.StatusConflict,
			wantResponse: appError.NewErrorResponse("PR_EXISTS", "pr already exists"),
		},
		{
			name: "user not found",
			body: `{"pull_request_id":"123","pull_request_name":"Feature","author_id":"1"}`,
			mock: func() {
				mockCreator.EXPECT().
					Create(ctx, "123", "Feature", "1").
					Return(nil, appError.ErrUserNotFound)
			},
			wantStatus:   http.StatusNotFound,
			wantResponse: appError.NewErrorResponse("NOT_FOUND", "user not found"),
		},
		{
			name: "team not found",
			body: `{"pull_request_id":"123","pull_request_name":"Feature","author_id":"1"}`,
			mock: func() {
				mockCreator.EXPECT().
					Create(ctx, "123", "Feature", "1").
					Return(nil, appError.ErrTeamNotFound)
			},
			wantStatus:   http.StatusNotFound,
			wantResponse: appError.NewErrorResponse("NOT_FOUND", "team not found"),
		},
		{
			name: "internal error",
			body: `{"pull_request_id":"123","pull_request_name":"Feature","author_id":"1"}`,
			mock: func() {
				mockCreator.EXPECT().
					Create(ctx, "123", "Feature", "1").
					Return(nil, errors.New("db error"))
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
				"/pullRequest/create",
				bytes.NewBuffer([]byte(tt.body)),
			)

			handlerFn(c)

			require.Equal(t, tt.wantStatus, w.Code)

			respBody, _ := io.ReadAll(w.Body)

			expectedJSON, _ := json.Marshal(tt.wantResponse)
			require.JSONEq(t, string(expectedJSON), string(respBody))
		})
	}
}
