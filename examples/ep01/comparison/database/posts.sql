-- name: CreatePost :one
INSERT INTO posts (title, body)
VALUES (?, ?)
RETURNING id, title, body, created_at;

-- name: GetPost :one
SELECT id, title, body, created_at
FROM posts
WHERE id = ?;
