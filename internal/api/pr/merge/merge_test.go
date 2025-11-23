package merge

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

func TestMergePRHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockMerger := mocks.NewMockPrMerger(ctrl)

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
			body: `{"pull_request_id":"123"}`,
			mock: func() {
				mockMerger.EXPECT().
					Merge(ctx, "123").
					Return(&model.PullRequest{
						ID:                "123",
						Name:              "Fix bug",
						AuthorID:          "10",
						Status:            "merged",
						AssignedReviewers: []string{"7", "8"},
					}, nil)
			},
			wantStatus: http.StatusOK,
			wantResponse: model.PullRequest{
				ID:                "123",
				Name:              "Fix bug",
				AuthorID:          "10",
				Status:            "merged",
				AssignedReviewers: []string{"7", "8"},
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
			body:         `{"pull_request_id": 123}`,
			mock:         func() {},
			wantStatus:   http.StatusBadRequest,
			wantResponse: appError.NewErrorResponse("BAD_REQUEST", "invalid request body"),
		},
		{
			name: "PR not found",
			body: `{"pull_request_id":"999"}`,
			mock: func() {
				mockMerger.EXPECT().
					Merge(ctx, "999").
					Return(nil, appError.ErrPRNotFound)
			},
			wantStatus:   http.StatusNotFound,
			wantResponse: appError.NewErrorResponse("NOT_FOUND", "PR Not Found"),
		},
		{
			name: "internal error",
			body: `{"pull_request_id":"123"}`,
			mock: func() {
				mockMerger.EXPECT().
					Merge(ctx, "123").
					Return(nil, errors.New("db fail"))
			},
			wantStatus:   http.StatusInternalServerError,
			wantResponse: appError.NewErrorResponse("INTERNAL", "internal server error"),
		},
	}

	handlerFn := New(ctx, log, mockMerger)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			c.Request = httptest.NewRequest(
				http.MethodPost,
				"/pullRequest/merge",
				bytes.NewBuffer([]byte(tt.body)),
			)

			handlerFn(c)

			require.Equal(t, tt.wantStatus, w.Code)

			respBytes, _ := io.ReadAll(w.Body)

			expJSON, _ := json.Marshal(tt.wantResponse)
			require.JSONEq(t, string(expJSON), string(respBytes))
		})
	}
}
