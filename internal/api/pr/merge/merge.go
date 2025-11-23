package merge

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

//go:generate mockgen -source=merge.go -destination=../mocks/mock_pr_merger.go -package=mocks
type PrMerger interface {
	Merge(ctx context.Context, prID string) (*model.PullRequest, error)
}

type Request struct {
	ID string `json:"pull_request_id" binding:"required"`
}

func New(
	ctx context.Context,
	log *slog.Logger,
	prMerger PrMerger,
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

		pr, err := prMerger.Merge(ctx, req.ID)
		if err != nil {
			if errors.Is(err, appError.ErrPRNotFound) {
				c.JSON(http.StatusNotFound, appError.NewErrorResponse("NOT_FOUND", "PR Not Found"))
				return
			}

			log.Error("failed to merge PR", slog.String("error", err.Error()))

			c.JSON(http.StatusInternalServerError, appError.NewErrorResponse("INTERNAL", "internal server error"))
			return
		}

		c.JSON(http.StatusOK, pr)
	}
}
