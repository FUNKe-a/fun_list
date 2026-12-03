-- name: GetMedia :one
SELECT * FROM media
WHERE media_id = ? LIMIT 1;

-- name: ListMedia :many
SELECT * FROM media
ORDER BY media_id DESC
LIMIT sqlc.arg('page_size') OFFSET sqlc.arg('offset');

-- name: ListMediaByDirector :many
SELECT * FROM media
WHERE director_id = sqlc.arg('director_id')
ORDER BY released_at IS NULL, released_at DESC, media_id DESC
LIMIT sqlc.arg('page_size') OFFSET sqlc.arg('offset');

-- name: CountMediaByDirector :one
SELECT COUNT(*) FROM media WHERE director_id = sqlc.arg('director_id');
-- name: CountMedia :one
SELECT COUNT(*) FROM media;

-- name: CreateMedia :one
INSERT INTO media (
	title, director_id,
	released_at, synopsis
) VALUES (
	?, ?,
	?, ?
)
RETURNING *;

-- Delete the media's comments first (foreign key).
-- name: DeleteMedia :execrows
DELETE FROM media
WHERE media_id = ?;

-- name: UpdateMedia :one
UPDATE media
set title = ?,
director_id = ?,
released_at = ?,
synopsis = ?
WHERE media_id = ?
RETURNING *;
