package set_is_active

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	appError "github.com/sborsh1kmusora/pr-assign-service/internal/errors"
	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
)

//go:generate mockgen -source=set_is_active.go -destination=../mocks/mock_user_setter.go -package=mocks
type UserSetter interface {
	SetIsActive(ctx context.Context, userID string, isActive bool) (*model.User, error)
}

type Request struct {
	UserID   string `json:"user_id" binding:"required"`
	IsActive *bool  `json:"is_active" binding:"required"`
}

func New(
	ctx context.Context,
	log *slog.Logger,
	userSetter UserSetter,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req Request

		if err := c.ShouldBindJSON(&req); err != nil {
			if errors.Is(err, io.EOF) {
				log.Error("request body is empty")

				c.JSON(http.StatusBadRequest, appError.NewErrorResponse("BAD_REQUEST", "request body is empty"))
				return
			}
			log.Error("failed to decode request body", slog.String("error", err.Error()))

			c.JSON(http.StatusBadRequest, appError.NewErrorResponse("BAD_REQUEST", "invalid request body"))
			return
		}

		log.Debug("request body received", slog.Any("request", req))

		user, err := userSetter.SetIsActive(ctx, req.UserID, *req.IsActive)
		if err != nil {
			if errors.Is(err, appError.ErrUserNotFound) {
				log.Warn("user not found", slog.String("user_id", req.UserID))

				c.JSON(http.StatusNotFound, appError.NewErrorResponse("NOT_FOUND", "user not found"))
				return
			}

			log.Error("failed to set is active", slog.String("error", err.Error()))

			c.JSON(http.StatusInternalServerError, appError.NewErrorResponse("INTERNAL", "internal server error"))
			return
		}

		c.JSON(http.StatusOK, *user)
	}
}
