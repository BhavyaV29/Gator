-- name: GetPostsUser :many
SELECT posts.* FROM posts 
INNER JOIN feeds ON feeds.id=posts.feed_id
WHERE feeds.user_id=$1
ORDER BY posts.published_at DESC
LIMIT $2;