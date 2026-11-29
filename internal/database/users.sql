-- name: FindUserByEmail :one
SELECT id, CAST(COALESCE(hashed_password, '') AS TEXT) AS hashed_password
FROM users
WHERE email = sqlc.arg(email) COLLATE NOCASE;

-- name: FindUserByID :one
SELECT id, email
FROM users
WHERE id = sqlc.arg(id);

-- name: InsertUser :execresult
INSERT INTO users (id, email, hashed_password)
SELECT sqlc.arg(user_id), sqlc.arg(email), CAST(sqlc.arg(hashed_password) AS TEXT)
WHERE NOT EXISTS (SELECT 1 FROM users WHERE email = sqlc.arg(email) COLLATE NOCASE)
ON CONFLICT(email) DO NOTHING;
