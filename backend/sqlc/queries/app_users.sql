-- name: GetUsers :one
SELECT * FROM app_users
WHERE user_id = ? LIMIT 1;

-- name: GetUserByUsername :one
SELECT * FROM app_users
WHERE username = ? LIMIT 1;

-- name: GetUserByUserID :one
SELECT * FROM app_users
WHERE user_id = ? LIMIT 1;

-- name: ListUsers :many
SELECT * FROM app_users;

-- name: CreateUser :one
INSERT INTO app_users (
	username, email,
	password_hash
) VALUES (
	?, ?,
	?
)
RETURNING *;

-- name: DeleteUser :exec
DELETE FROM app_users
WHERE user_id = ?;

-- name: UpdateUser :one
UPDATE app_users
set username = ?,
email = ?,
password_hash = ?,
role = ?
WHERE user_id = ?
RETURNING *;

-- Admin panel. Never selects password_hash.
-- q filters by username or email ('' matches everyone).
-- name: ListUsersPage :many
SELECT user_id, username, email, role FROM app_users
WHERE username LIKE '%' || CAST(sqlc.arg('q') AS TEXT) || '%'
   OR email LIKE '%' || CAST(sqlc.arg('q') AS TEXT) || '%'
ORDER BY user_id
LIMIT sqlc.arg('page_size') OFFSET sqlc.arg('offset');

-- name: CountUsers :one
SELECT COUNT(*) FROM app_users
WHERE username LIKE '%' || CAST(sqlc.arg('q') AS TEXT) || '%'
   OR email LIKE '%' || CAST(sqlc.arg('q') AS TEXT) || '%';

-- name: UpdateUserRole :one
UPDATE app_users
SET role = sqlc.arg('role')
WHERE user_id = sqlc.arg('user_id')
RETURNING user_id, username, email, role;
