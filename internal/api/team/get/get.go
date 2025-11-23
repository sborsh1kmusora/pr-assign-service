package get

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	appError "github.com/sborsh1kmusora/pr-assign-service/internal/errors"
	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
)

//go:generate mockgen -source=get.go -destination=../mocks/mock_team_getter.go -package=mocks
type TeamGetter interface {
	Get(ctx context.Context, name string) (*model.Team, error)
}

func New(
	ctx context.Context,
	log *slog.Logger,
	teamGetter TeamGetter,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		teamName := c.Query("team_name")
		if teamName == "" {
			log.Error("team_name is required")

			c.JSON(http.StatusBadRequest, appError.NewErrorResponse("BAD_REQUEST", "team_name is required"))
			return
		}

		team, err := teamGetter.Get(ctx, teamName)
		if err != nil {
			if errors.Is(err, appError.ErrTeamNotFound) {
				log.Warn("team not found", slog.String("team_name", teamName))

				c.JSON(http.StatusNotFound, appError.NewErrorResponse("NOT_FOUND", "team not found"))
				return
			}

			log.Error("failed to get team by name",
				slog.String("team_name", teamName),
				slog.String("error", err.Error()),
			)

			c.JSON(http.StatusInternalServerError, appError.NewErrorResponse("INTERNAL", "internal server error"))
			return
		}

		c.JSON(http.StatusOK, team)
	}
}
