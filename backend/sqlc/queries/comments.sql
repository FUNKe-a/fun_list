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

-- A user's own reviews for their profile page, newest first, with the
-- title of the media each one is about.
-- name: ListUserComments :many
SELECT
	c.comment_id, c.media_id, c.content, c.rating, c.created_at,
	m.title AS media_title
FROM comments c
JOIN media m ON m.media_id = c.media_id
WHERE c.user_id = sqlc.arg('user_id')
ORDER BY c.comment_id DESC
LIMIT sqlc.arg('page_size') OFFSET sqlc.arg('offset');

-- name: CountUserComments :one
SELECT COUNT(*) FROM comments WHERE user_id = sqlc.arg('user_id');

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

-- The logged-in user's review of one media, if they've written one.
-- name: GetUserMediaComment :one
SELECT
	c.comment_id, c.user_id, c.media_id, c.content, c.rating, c.created_at,
	u.username
FROM comments c
JOIN app_users u ON u.user_id = c.user_id
WHERE c.media_id = sqlc.arg('media_id') AND c.user_id = sqlc.arg('user_id');
