-- name: GetComment :one
SELECT
	c.comment_id, c.user_id, c.media_id, c.content, c.rating, c.created_at,
	u.username
FROM comments c
JOIN app_users u ON u.user_id = c.user_id
WHERE c.comment_id = ? LIMIT 1;

-- name: ListComments :many
SELECT * FROM comments;

-- Newest first. Pass before = 0 for the first page; for the next page pass
-- the comment_id of the last comment you got.
-- name: ListMediaComments :many
SELECT
	c.comment_id, c.user_id, c.media_id, c.content, c.rating, c.created_at,
	u.username
FROM comments c
JOIN app_users u ON u.user_id = c.user_id
WHERE c.media_id = sqlc.arg('media_id')
  AND c.comment_id < sqlc.arg('before')
ORDER BY c.comment_id DESC
LIMIT sqlc.arg('page_size');

-- name: CreateComment :one
INSERT INTO comments (
	user_id, media_id,
	content, rating
) VALUES (
	?, ?,
	?, ?
)
RETURNING *;

-- name: DeleteMediaComments :exec
DELETE FROM comments
WHERE media_id = ?;

-- name: DeleteComment :exec
DELETE FROM comments
WHERE comment_id = ?;

-- name: UpdateComment :one
UPDATE comments
SET content = ?,
    rating = ?
WHERE comment_id = ?
RETURNING *;
