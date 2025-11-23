package get_review

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	appError "github.com/sborsh1kmusora/pr-assign-service/internal/errors"
	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
)

//go:generate mockgen -source=get_review.go -destination=../mocks/mock_user_getter.go -package=mocks
type ReviewGetter interface {
	GetReviewPRs(ctx context.Context, userID string) ([]model.PullRequestShort, error)
}

type Response struct {
	UserID string                   `json:"user_id"`
	Prs    []model.PullRequestShort `json:"pull_requests"`
}

func New(
	ctx context.Context,
	log *slog.Logger,
	service ReviewGetter,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Query("user_id")
		if userID == "" {
			c.JSON(http.StatusBadRequest, appError.NewErrorResponse("BAD_REQUEST", "missing user_id"))
			return
		}

		prs, err := service.GetReviewPRs(ctx, userID)
		if err != nil {
			log.Error("failed to get review PRs", slog.String("error", err.Error()))

			c.JSON(http.StatusInternalServerError, appError.NewErrorResponse("INTERNAL", "internal server error"))
			return
		}

		c.JSON(http.StatusOK, Response{
			UserID: userID,
			Prs:    prs,
		})
	}
}
