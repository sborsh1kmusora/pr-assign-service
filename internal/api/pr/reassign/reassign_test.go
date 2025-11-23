package reassign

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
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	"github.com/sborsh1kmusora/pr-assign-service/internal/api/pr/mocks"
	appError "github.com/sborsh1kmusora/pr-assign-service/internal/errors"
	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
)

func TestReassignPRHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAssigner := mocks.NewMockPrAssigner(ctrl)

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
			name: "success reassign",
			body: `{"pull_request_id":"123","old_user_id":"10"}`,
			mock: func() {
				mockAssigner.EXPECT().
					Reassign(ctx, "123", "10").
					Return(&model.PullRequest{
						ID:                "123",
						Name:              "Fix bug",
						AuthorID:          "10",
						Status:            "assigned",
						AssignedReviewers: []string{"25"},
					}, "25", nil)
			},
			wantStatus: http.StatusOK,
			wantResponse: map[string]any{
				"pr": map[string]any{
					"pull_request_id":   "123",
					"pull_request_name": "Fix bug",
					"author_id":         "10",
					"status":            "assigned",
					"assigned_reviewers": []any{
						"25",
					},
					"createdAt": time.Time{},
				},
				"replaced_by": "25",
			},
		},
		{
			name:         "invalid json",
			body:         `{"pull_request_id":123}`,
			mock:         func() {},
			wantStatus:   http.StatusBadRequest,
			wantResponse: appError.NewErrorResponse("BAD_REQUEST", "invalid request body"),
		},
		{
			name:         "empty body",
			body:         ``,
			mock:         func() {},
			wantStatus:   http.StatusBadRequest,
			wantResponse: appError.NewErrorResponse("BAD_REQUEST", "request body is empty"),
		},
		{
			name: "PR not found",
			body: `{"pull_request_id":"123","old_user_id":"10"}`,
			mock: func() {
				mockAssigner.EXPECT().
					Reassign(ctx, "123", "10").
					Return(nil, "", appError.ErrPRNotFound)
			},
			wantStatus:   http.StatusNotFound,
			wantResponse: appError.NewErrorResponse("NOT_FOUND", appError.ErrPRNotFound.Error()),
		},
		{
			name: "User not found",
			body: `{"pull_request_id":"123","old_user_id":"10"}`,
			mock: func() {
				mockAssigner.EXPECT().
					Reassign(ctx, "123", "10").
					Return(nil, "", appError.ErrUserNotFound)
			},
			wantStatus:   http.StatusNotFound,
			wantResponse: appError.NewErrorResponse("NOT_FOUND", appError.ErrUserNotFound.Error()),
		},
		{
			name: "PR merged",
			body: `{"pull_request_id":"123","old_user_id":"10"}`,
			mock: func() {
				mockAssigner.EXPECT().
					Reassign(ctx, "123", "10").
					Return(nil, "", appError.ErrPRMerged)
			},
			wantStatus:   http.StatusConflict,
			wantResponse: appError.NewErrorResponse("PR_MERGED", appError.ErrPRMerged.Error()),
		},
		{
			name: "Not assigned",
			body: `{"pull_request_id":"123","old_user_id":"10"}`,
			mock: func() {
				mockAssigner.EXPECT().
					Reassign(ctx, "123", "10").
					Return(nil, "", appError.ErrNotAssigned)
			},
			wantStatus:   http.StatusConflict,
			wantResponse: appError.NewErrorResponse("NOT_ASSIGNED", appError.ErrNotAssigned.Error()),
		},
		{
			name: "No candidate found",
			body: `{"pull_request_id":"123","old_user_id":"10"}`,
			mock: func() {
				mockAssigner.EXPECT().
					Reassign(ctx, "123", "10").
					Return(nil, "", appError.ErrNoCandidate)
			},
			wantStatus:   http.StatusConflict,
			wantResponse: appError.NewErrorResponse("NO_CANDIDATE", appError.ErrNoCandidate.Error()),
		},
		{
			name: "internal error",
			body: `{"pull_request_id":"123","old_user_id":"10"}`,
			mock: func() {
				mockAssigner.EXPECT().
					Reassign(ctx, "123", "10").
					Return(nil, "", errors.New("db error"))
			},
			wantStatus:   http.StatusInternalServerError,
			wantResponse: appError.NewErrorResponse("INTERNAL", "internal server error"),
		},
	}

	handlerFn := New(ctx, log, mockAssigner)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(
				http.MethodPost,
				"/pullRequest/reassign",
				bytes.NewBuffer([]byte(tt.body)),
			)

			handlerFn(c)

			require.Equal(t, tt.wantStatus, w.Code)

			var actual map[string]any
			_ = json.Unmarshal(w.Body.Bytes(), &actual)

			expJSON, _ := json.Marshal(tt.wantResponse)
			var expected map[string]any
			_ = json.Unmarshal(expJSON, &expected)

			for k, v := range expected {
				require.Equal(t, v, actual[k], "field mismatch: %s", k)
			}
		})
	}
}
