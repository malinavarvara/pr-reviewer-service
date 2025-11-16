-- name: CreateTeam :one
INSERT INTO teams (
  external_id,
  description
) VALUES (
  $1, $2
) RETURNING *;

-- name: GetTeamByExternalID :one
SELECT * FROM teams
WHERE external_id = $1 LIMIT 1;

-- name: GetTeamByID :one
SELECT * FROM teams
WHERE id = $1 LIMIT 1;

-- name: ListTeams :many
SELECT * FROM teams
ORDER BY id
LIMIT $1
OFFSET $2;

-- name: UpdateTeam :one
UPDATE teams
SET
  description = $2
WHERE external_id = $1
RETURNING *;

-- name: DeleteTeam :exec
DELETE FROM teams
WHERE external_id = $1;