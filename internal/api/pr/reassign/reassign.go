package reassign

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

type Request struct {
	PullRequestID string `json:"pull_request_id" binding:"required"`
	OldUserID     string `json:"old_user_id" binding:"required"`
}

type Response struct {
	Pr         *model.PullRequest `json:"pr"`
	ReplacedBy string             `json:"replaced_by"`
}

//go:generate mockgen -source=reassign.go -destination=../mocks/mock_pr_assigner.go -package=mocks
type PrAssigner interface {
	Reassign(ctx context.Context, prID, oldUserID string) (*model.PullRequest, string, error)
}

func New(
	ctx context.Context,
	log *slog.Logger,
	prAssigner PrAssigner,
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

		pr, newReviewer, err := prAssigner.Reassign(ctx, req.PullRequestID, req.OldUserID)
		if err != nil {
			switch {
			case errors.Is(err, appError.ErrPRNotFound), errors.Is(err, appError.ErrUserNotFound):
				log.Warn("PR not found")
				c.JSON(http.StatusNotFound, appError.NewErrorResponse("NOT_FOUND", err.Error()))
			case errors.Is(err, appError.ErrPRMerged):
				log.Warn("PR merged")
				c.JSON(http.StatusConflict, appError.NewErrorResponse("PR_MERGED", err.Error()))
			case errors.Is(err, appError.ErrNotAssigned):
				log.Warn("PR not assigned")
				c.JSON(http.StatusConflict, appError.NewErrorResponse("NOT_ASSIGNED", err.Error()))
			case errors.Is(err, appError.ErrNoCandidate):
				log.Warn("PR not assigned")
				c.JSON(http.StatusConflict, appError.NewErrorResponse("NO_CANDIDATE", err.Error()))
			default:
				c.JSON(http.StatusInternalServerError, appError.NewErrorResponse("INTERNAL", "internal server error"))
			}
			return
		}

		c.JSON(http.StatusOK, Response{
			Pr:         pr,
			ReplacedBy: newReviewer,
		})
	}
}
