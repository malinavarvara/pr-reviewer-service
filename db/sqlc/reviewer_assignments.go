package db

import (
	"context"
)

const listReviewerAssignmentsByPullRequest = `SELECT id, pull_request_id, reviewer_id, assigned_at
FROM pull_request_reviewers
WHERE pull_request_id = $1
ORDER BY assigned_at`

func (q *Queries) ListReviewerAssignmentsByPullRequest(ctx context.Context, pullRequestID int64) ([]PullRequestReviewer, error) {
	rows, err := q.db.QueryContext(ctx, listReviewerAssignmentsByPullRequest, pullRequestID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assignments []PullRequestReviewer
	for rows.Next() {
		var assignment PullRequestReviewer
		if err := rows.Scan(
			&assignment.ID,
			&assignment.PullRequestID,
			&assignment.ReviewerID,
			&assignment.AssignedAt,
		); err != nil {
			return nil, err
		}
		assignments = append(assignments, assignment)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return assignments, nil
}
