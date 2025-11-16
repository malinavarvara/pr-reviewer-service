-- name: AssignReviewer :one
INSERT INTO pull_request_reviewers (
  pull_request_id,
  reviewer_id
) VALUES (
  $1, $2
) RETURNING *;

-- name: GetReviewersByPullRequest :many
SELECT
  r.id,
  r.assigned_at,
  u.external_id AS reviewer_external_id,
  u.username AS reviewer_username,
  u.is_active AS reviewer_is_active,
  u.team_id AS reviewer_team_id
FROM pull_request_reviewers r
JOIN users u ON r.reviewer_id = u.id
WHERE r.pull_request_id = $1
ORDER BY r.assigned_at;

-- name: CountAssignedPullRequestsByUser :one
SELECT COUNT(*) FROM pull_request_reviewers
WHERE reviewer_id = $1;

-- name: GetAssignedPullRequestsByUser :many
SELECT
  pr.external_id,
  pr.title,
  pr.status,
  pr.created_at
FROM pull_request_reviewers r
JOIN pull_requests pr ON r.pull_request_id = pr.id
WHERE r.reviewer_id = $1
ORDER BY pr.created_at DESC
LIMIT $2
OFFSET $3;

-- name: RemoveReviewer :exec
DELETE FROM pull_request_reviewers
WHERE pull_request_id = $1 AND reviewer_id = $2;