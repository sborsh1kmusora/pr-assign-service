package team

import (
	"context"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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

func (r *repo) Insert(ctx context.Context, team model.Team) (err error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("starting tx: %w", err)
	}
	defer func() {
		var e error
		if err == nil {
			e = tx.Commit(ctx)
		} else {
			e = tx.Rollback(ctx)
		}
		if err == nil && e != nil {
			err = fmt.Errorf("finishing tx: %w", e)
		}
	}()

	query, args, err := r.sb.
		Insert("teams").
		Columns("name").
		Values(team.Name).
		ToSql()
	if err != nil {
		return fmt.Errorf("inserting team: %w", err)
	}

	_, err = tx.Exec(ctx, query, args...)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return appError.ErrTeamExists
		}
		return fmt.Errorf("inserting team: %w", err)
	}

	for _, m := range team.Members {
		query, args, err = r.sb.
			Insert("users").
			Columns("id", "username", "team_name", "is_active").
			Values(m.UserID, m.Username, team.Name, m.IsActive).
			Suffix(`ON CONFLICT (id) DO UPDATE SET 
                        username = EXCLUDED.username,
                        team_name = EXCLUDED.team_name,
                        is_active = EXCLUDED.is_active`).
			ToSql()
		if err != nil {
			return fmt.Errorf("inserting members: %w", err)
		}

		_, err := tx.Exec(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("upserting user: %w", err)
		}
	}

	return nil
}

func (r *repo) GetByName(ctx context.Context, name string) (team *model.Team, err error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("starting tx: %w", err)
	}
	defer func() {
		var e error
		if err == nil {
			e = tx.Commit(ctx)
		} else {
			e = tx.Rollback(ctx)
		}
		if err == nil && e != nil {
			err = fmt.Errorf("finishing tx: %w", e)
		}
	}()

	var exists bool
	err = tx.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM teams WHERE name=$1)",
		name,
	).Scan(&exists)
	if err != nil {
		return nil, fmt.Errorf("check team exists: %w", err)
	}
	if !exists {
		return nil, appError.ErrTeamNotFound
	}

	team = &model.Team{Name: name}

	usersQuery, userArgs, err := r.sb.
		Select("id", "username", "is_active").
		From("users").
		Where(squirrel.Eq{"team_name": name}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("selecting users: %w", err)
	}

	rows, err := tx.Query(ctx, usersQuery, userArgs...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appError.ErrTeamNotFound
		}
		return nil, fmt.Errorf("select users: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var m model.TeamMember
		if err := rows.Scan(&m.UserID, &m.Username, &m.IsActive); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		team.Members = append(team.Members, m)
	}

	return team, nil
}

func (r *repo) Exists(ctx context.Context, teamName string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM teams WHERE name=$1)",
		teamName,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check team exists: %w", err)
	}

	return exists, nil
}
