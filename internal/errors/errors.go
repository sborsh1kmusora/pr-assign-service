package errors

import (
	"errors"

	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
)

var (
	ErrTeamExists   = errors.New("team already exists")
	ErrTeamNotFound = errors.New("team not found")
	ErrUserNotFound = errors.New("user not found")
	ErrPRExists     = errors.New("PR already exists")
	ErrPRNotFound   = errors.New("PR not found")
	ErrPRMerged     = errors.New("cannot reassign on merged PR")
	ErrNotAssigned  = errors.New("reviewer is not assigned to this PR")
	ErrNoCandidate  = errors.New("no active replacement candidate in team")
)

func NewErrorResponse(code, message string) model.ErrorResponse {
	var e model.ErrorResponse
	e.Error.Code = code
	e.Error.Message = message
	return e
}
