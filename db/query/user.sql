-- name: CreateUser :one
INSERT INTO users (
  external_id,
  username,
  is_active,
  team_id
) VALUES (
  $1, $2, $3, $4
) RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1 LIMIT 1;

-- name: GetUserByExternalID :one
SELECT * FROM users
WHERE external_id = $1 LIMIT 1;

-- name: ListUsers :many
SELECT * FROM users
ORDER BY id
LIMIT $1
OFFSET $2;

-- name: ListActiveUsersByTeam :many
SELECT * FROM users
WHERE team_id = $1 AND is_active = TRUE
ORDER BY id;

-- name: ListUsersByTeamID :many
SELECT * FROM users
WHERE team_id = $1
ORDER BY username;

-- name: UpdateUserTeam :one
UPDATE users
SET
  team_id = $2,
  updated_at = now()
WHERE external_id = $1
RETURNING *;

-- name: UpdateUser :one
UPDATE users
SET
  username = $2,
  is_active = $3,
  team_id = $4,
  updated_at = now()
WHERE external_id = $1
RETURNING *;

-- name: UpdateUserActiveStatus :one
UPDATE users
SET
  is_active = $2,
  updated_at = now()
WHERE external_id = $1
RETURNING *;

-- name: DeleteUser :exec
DELETE FROM users
WHERE external_id = $1;