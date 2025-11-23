package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	appError "github.com/sborsh1kmusora/pr-assign-service/internal/errors"
	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
)

type repo struct {
	pool *pgxpool.Pool
	sb   squirrel.StatementBuilderType
}

func New(pool *pgxpool.Pool) *repo {
	return &repo{
		pool: pool,
		sb:   squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

func (r *repo) SetIsActive(ctx context.Context, userID string, isActive bool) (*model.User, error) {
	query, args, err := r.sb.
		Update("users").
		Set("is_active", isActive).
		Where(squirrel.Eq{"id": userID}).
		Suffix("RETURNING id, username, team_name, is_active").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("updating user: %w", err)
	}

	var user model.User

	err = r.pool.QueryRow(ctx, query, args...).Scan(
		&user.ID,
		&user.Username,
		&user.TeamName,
		&user.IsActive,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appError.ErrUserNotFound
		}
		return nil, fmt.Errorf("updating user is_active: %w", err)
	}

	return &user, nil
}

func (r *repo) GetByID(ctx context.Context, id string) (*model.User, error) {
	q, args, err := r.sb.Select("id", "username", "team_name", "is_active").
		From("users").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("selecting user: %w", err)
	}

	var u model.User

	err = r.pool.QueryRow(ctx, q, args...).Scan(&u.ID, &u.Username, &u.TeamName, &u.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, appError.ErrUserNotFound
	}

	return &u, err
}

func (r *repo) FindActiveTeammates(ctx context.Context, team, authorID string) ([]string, error) {
	q, args, err := r.sb.Select("id").
		From("users").
		Where(squirrel.Eq{"team_name": team}).
		Where("is_active = TRUE").
		Where("id <> ?", authorID).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("selecting active teammates: %w", err)
	}

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		result = append(result, id)
	}

	return result, nil
}
