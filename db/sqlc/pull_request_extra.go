package db

import (
	"context"
)

const getPullRequestByID = `SELECT id, external_id, title, author_id, status, created_at, updated_at, merged_at
FROM pull_requests
WHERE id = $1
LIMIT 1`

const updatePullRequestStatusManual = `UPDATE pull_requests
SET
  status = $2::text,
  updated_at = now(),
  merged_at = CASE WHEN $2::text = 'MERGED' THEN now() ELSE merged_at END
WHERE external_id = $1
RETURNING id, external_id, title, author_id, status, created_at, updated_at, merged_at`

func (q *Queries) GetPullRequestByID(ctx context.Context, id int64) (PullRequest, error) {
	row := q.db.QueryRowContext(ctx, getPullRequestByID, id)
	var pr PullRequest
	err := row.Scan(
		&pr.ID,
		&pr.ExternalID,
		&pr.Title,
		&pr.AuthorID,
		&pr.Status,
		&pr.CreatedAt,
		&pr.UpdatedAt,
		&pr.MergedAt,
	)
	return pr, err
}

type UpdatePullRequestStatusSimpleParams struct {
	ExternalID string
	Status     string
}

func (q *Queries) UpdatePullRequestStatusSimple(ctx context.Context, arg UpdatePullRequestStatusSimpleParams) (PullRequest, error) {
	row := q.db.QueryRowContext(ctx, updatePullRequestStatusManual, arg.ExternalID, arg.Status)
	var pr PullRequest
	err := row.Scan(
		&pr.ID,
		&pr.ExternalID,
		&pr.Title,
		&pr.AuthorID,
		&pr.Status,
		&pr.CreatedAt,
		&pr.UpdatedAt,
		&pr.MergedAt,
	)
	return pr, err
}
