-- +migrate Up
-- A user can review each media only once. Before adding the rule, keep only
-- the newest review where someone already has more than one for a title.
DELETE FROM comments
WHERE comment_id NOT IN (
	SELECT MAX(comment_id) FROM comments GROUP BY user_id, media_id
);

CREATE UNIQUE INDEX comments_one_per_user_media ON comments (user_id, media_id);

-- +migrate Down
DROP INDEX comments_one_per_user_media;
