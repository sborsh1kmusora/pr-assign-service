package add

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

//go:generate mockgen -source=add.go -destination=../mocks/mock_team_creator.go -package=mocks
type TeamCreator interface {
	Create(ctx context.Context, team model.Team) error
}

func New(
	ctx context.Context,
	log *slog.Logger,
	teamCreator TeamCreator,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		var res model.Team
		if err := c.ShouldBindJSON(&res); err != nil {
			if errors.Is(err, io.EOF) {
				log.Error("request body is empty")

				c.JSON(http.StatusBadRequest, appError.NewErrorResponse("BAD_REQUEST", "request body is empty"))
				return
			}
			log.Error("failed to decode request body", slog.String("error", err.Error()))

			c.JSON(http.StatusBadRequest, appError.NewErrorResponse("BAD_REQUEST", "invalid request body"))
			return
		}

		log.Debug("request body received", slog.Any("request", res))

		if err := teamCreator.Create(ctx, res); err != nil {
			if errors.Is(err, appError.ErrTeamExists) {
				log.Warn("team already exists")

				c.JSON(http.StatusBadRequest, appError.NewErrorResponse("TEAM_EXISTS", "team already exists"))
				return
			}

			log.Error("failed to create team", slog.String("error", err.Error()))

			c.JSON(http.StatusInternalServerError, appError.NewErrorResponse("INTERNAL", "internal server error"))
			return
		}

		c.JSON(http.StatusCreated, res)
	}
}
