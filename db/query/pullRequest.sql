-- name: CreatePullRequest :one
INSERT INTO pull_requests (
  external_id,
  title,
  author_id,
  status
) VALUES (
  $1, $2, $3, $4
) RETURNING *;

-- name: GetPullRequestByExternalID :one
SELECT * FROM pull_requests
WHERE external_id = $1 LIMIT 1;

-- name: ListPullRequests :many
SELECT * FROM pull_requests
ORDER BY created_at DESC
LIMIT $1
OFFSET $2;

-- name: UpdatePullRequestStatus :one
UPDATE pull_requests
SET
  status = $2,
  updated_at = now(),
  merged_at = CASE WHEN $2 = 'MERGED' THEN now() ELSE merged_at END
WHERE external_id = $1
RETURNING *;

-- name: DeletePullRequest :exec
DELETE FROM pull_requests
WHERE external_id = $1;