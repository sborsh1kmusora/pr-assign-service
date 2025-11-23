package set_is_active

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

	"github.com/sborsh1kmusora/pr-assign-service/internal/api/user/mocks"
	appError "github.com/sborsh1kmusora/pr-assign-service/internal/errors"
	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
)

func TestSetIsActiveHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSetter := mocks.NewMockUserSetter(ctrl)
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
			body: `{"user_id":"10","is_active":true}`,
			mock: func() {
				mockSetter.EXPECT().
					SetIsActive(gomock.Any(), "10", true).
					Return(&model.User{ID: "10", Username: "Alice", IsActive: true}, nil)
			},
			wantStatus: http.StatusOK,
			wantResponse: model.User{
				ID:       "10",
				Username: "Alice",
				IsActive: true,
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
			body:         `{"user_id":10,"is_active":true}`,
			mock:         func() {},
			wantStatus:   http.StatusBadRequest,
			wantResponse: appError.NewErrorResponse("BAD_REQUEST", "invalid request body"),
		},
		{
			name: "user not found",
			body: `{"user_id":"999","is_active":true}`,
			mock: func() {
				mockSetter.EXPECT().
					SetIsActive(gomock.Any(), "999", true).
					Return(nil, appError.ErrUserNotFound)
			},
			wantStatus:   http.StatusNotFound,
			wantResponse: appError.NewErrorResponse("NOT_FOUND", "user not found"),
		},
		{
			name: "internal error",
			body: `{"user_id":"10","is_active":true}`,
			mock: func() {
				mockSetter.EXPECT().
					SetIsActive(gomock.Any(), "10", true).
					Return(nil, errors.New("db error"))
			},
			wantStatus:   http.StatusInternalServerError,
			wantResponse: appError.NewErrorResponse("INTERNAL", "internal server error"),
		},
	}

	handlerFn := New(ctx, log, mockSetter)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/user/setIsActive", bytes.NewBuffer([]byte(tt.body)))

			handlerFn(c)

			require.Equal(t, tt.wantStatus, w.Code)

			if tt.wantStatus == http.StatusOK {
				var actual model.User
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
