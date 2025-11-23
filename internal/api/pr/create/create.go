package create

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

//go:generate mockgen -source=create.go -destination=../mocks/mock_pr_creator.go -package=mocks
type PrCreator interface {
	Create(ctx context.Context, prID, prName, authorID string) (*model.PullRequest, error)
}

type Request struct {
	ID       string `json:"pull_request_id" binding:"required"`
	Name     string `json:"pull_request_name" binding:"required"`
	AuthorID string `json:"author_id" binding:"required"`
}

func New(
	ctx context.Context,
	log *slog.Logger,
	prCreator PrCreator,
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

		pr, err := prCreator.Create(ctx, req.ID, req.Name, req.AuthorID)
		if err != nil {
			switch {
			case errors.Is(err, appError.ErrPRExists):
				log.Warn("PR already exists")

				c.JSON(http.StatusConflict, appError.NewErrorResponse("PR_EXISTS", "pr already exists"))
			case errors.Is(err, appError.ErrUserNotFound):
				log.Warn("User not found")

				c.JSON(http.StatusNotFound, appError.NewErrorResponse("NOT_FOUND", "user not found"))
			case errors.Is(err, appError.ErrTeamNotFound):
				log.Warn("Team not found")

				c.JSON(http.StatusNotFound, appError.NewErrorResponse("NOT_FOUND", "team not found"))
			default:
				log.Error("failed to create pull request", slog.String("error", err.Error()))

				c.JSON(http.StatusInternalServerError, appError.NewErrorResponse("INTERNAL", "internal server error"))
			}
			return
		}

		c.JSON(http.StatusCreated, *pr)
	}
}
