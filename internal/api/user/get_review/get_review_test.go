package get_review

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

	"github.com/sborsh1kmusora/pr-assign-service/internal/api/user/mocks"
	appError "github.com/sborsh1kmusora/pr-assign-service/internal/errors"
	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
)

func TestGetReviewPRsHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockReviewGetter(ctrl)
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
			name:  "success",
			query: "?user_id=10",
			mock: func() {
				mockService.EXPECT().
					GetReviewPRs(ctx, "10").
					Return([]model.PullRequestShort{
						{ID: "123", Name: "Fix bug", AuthorID: "1", Status: "assigned"},
						{ID: "124", Name: "Add feature", AuthorID: "2", Status: "review"},
					}, nil)
			},
			wantStatus: http.StatusOK,
			wantResponse: Response{
				UserID: "10",
				Prs: []model.PullRequestShort{
					{ID: "123", Name: "Fix bug", AuthorID: "1", Status: "assigned"},
					{ID: "124", Name: "Add feature", AuthorID: "2", Status: "review"},
				},
			},
		},
		{
			name:         "missing user_id",
			query:        "",
			mock:         func() {},
			wantStatus:   http.StatusBadRequest,
			wantResponse: appError.NewErrorResponse("BAD_REQUEST", "missing user_id"),
		},
		{
			name:  "internal error",
			query: "?user_id=10",
			mock: func() {
				mockService.EXPECT().
					GetReviewPRs(ctx, "10").
					Return(nil, errors.New("db error"))
			},
			wantStatus:   http.StatusInternalServerError,
			wantResponse: appError.NewErrorResponse("INTERNAL", "internal server error"),
		},
	}

	handlerFn := New(ctx, log, mockService)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/user/getReview"+tt.query, nil)

			handlerFn(c)

			require.Equal(t, tt.wantStatus, w.Code)

			if tt.wantStatus == http.StatusOK {
				var actual Response
				err := json.Unmarshal(w.Body.Bytes(), &actual)
				require.NoError(t, err)
				require.Equal(t, tt.wantResponse, actual)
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
