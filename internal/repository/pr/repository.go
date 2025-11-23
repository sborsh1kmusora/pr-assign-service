package pr

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	appError "github.com/sborsh1kmusora/pr-assign-service/internal/errors"
	"github.com/sborsh1kmusora/pr-assign-service/internal/model"
)

const (
	PullRequestStatusOpen   = "OPEN"
	PullRequestStatusMerged = "MERGED"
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

func (r *repo) Exists(ctx context.Context, prID string) (bool, error) {
	q, args, err := r.sb.
		Select("1").
		From("pull_requests").
		Where(squirrel.Eq{"id": prID}).
		ToSql()
	if err != nil {
		return false, fmt.Errorf("exists query: %w", err)
	}

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return false, err
	}

	return rows.Next(), nil
}

func (r *repo) Insert(ctx context.Context, pr model.PullRequest) (err error) {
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

	q, args, err := r.sb.Insert("pull_requests").
		Columns("id", "name", "author_id", "status", "created_at").
		Values(pr.ID, pr.Name, pr.AuthorID, PullRequestStatusOpen, pr.CreatedAt).
		ToSql()
	if err != nil {
		return fmt.Errorf("inserting pull request: %w", err)
	}

	if _, err := tx.Exec(ctx, q, args...); err != nil {
		return err
	}

	for _, reviewer := range pr.AssignedReviewers {
		insertRevQ, args, err := r.sb.Insert("pr_reviewers").
			Columns("pr_id", "reviewer_id").
			Values(pr.ID, reviewer).
			ToSql()
		if err != nil {
			return fmt.Errorf("inserting reviewer: %w", err)
		}
		if _, err := tx.Exec(ctx, insertRevQ, args...); err != nil {
			return err
		}
	}

	return nil
}

func (r *repo) SetMerged(ctx context.Context, prID string) error {
	mergedAt := time.Now()

	q, args, err := r.sb.
		Update("pull_requests").
		Set("status", PullRequestStatusMerged).
		Set("merged_at", mergedAt).
		Where(squirrel.Eq{"id": prID}).
		Where(squirrel.Eq{"status": PullRequestStatusOpen}).
		ToSql()
	if err != nil {
		return fmt.Errorf("updating pull request: %w", err)
	}

	if _, err := r.pool.Exec(ctx, q, args...); err != nil {
		return err
	}

	return nil
}

func (r *repo) GetByID(ctx context.Context, prID string) (*model.PullRequest, error) {
	query := `
		SELECT
    		pr.id,
    		pr.name,
    		pr.author_id,
    		pr.status,
    		pr.created_at,
    		pr.merged_at,
    		COALESCE(
        		ARRAY_AGG(r.reviewer_id ORDER BY r.reviewer_id) FILTER (WHERE r.reviewer_id IS NOT NULL),
        		'{}'
    		) AS reviewers
		FROM pull_requests pr
		LEFT JOIN pr_reviewers r ON r.pr_id = pr.id
		WHERE pr.id = $1
		GROUP BY pr.id;
	`
	row := r.pool.QueryRow(ctx, query, prID)

	var pr model.PullRequest
	var reviewers []string

	err := row.Scan(
		&pr.ID,
		&pr.Name,
		&pr.AuthorID,
		&pr.Status,
		&pr.CreatedAt,
		&pr.MergedAt,
		&reviewers,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appError.ErrPRNotFound
		}
		return nil, err
	}

	pr.AssignedReviewers = reviewers

	return &pr, nil
}

func (r *repo) UpdateReviewer(ctx context.Context, prID, oldReviewer, newReviewer string) error {
	q, args, err := r.sb.
		Update("pr_reviewers").
		Set("reviewer_id", newReviewer).
		Where(squirrel.Eq{
			"pr_id":       prID,
			"reviewer_id": oldReviewer,
		}).
		ToSql()
	if err != nil {
		return fmt.Errorf("build update: %w", err)
	}

	_, err = r.pool.Exec(ctx, q, args...)
	if err != nil {
		return fmt.Errorf("update reviewer: %w", err)
	}

	return nil
}

func (r *repo) GetReviewPRs(ctx context.Context, userID string) ([]model.PullRequestShort, error) {
	query := `
		SELECT
			pr.id,
			pr.name,
			pr.author_id,
			pr.status
		FROM pr_reviewers r
		JOIN pull_requests pr ON pr.id = r.pr_id
		WHERE r.reviewer_id = $1
		ORDER BY pr.created_at DESC
	`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []model.PullRequestShort

	for rows.Next() {
		var pr model.PullRequestShort
		err := rows.Scan(&pr.ID, &pr.Name, &pr.AuthorID, &pr.Status)
		if err != nil {
			return nil, err
		}
		result = append(result, pr)
	}

	return result, nil
}
