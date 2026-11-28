-- name: CountRecentSignupSessions :one
SELECT COUNT(*) AS count
FROM signup_sessions
WHERE email = sqlc.arg(email)
	AND created_at > datetime('now', '-60 seconds');

-- name: DeleteSignupSessionsByEmail :exec
DELETE FROM signup_sessions
WHERE email = sqlc.arg(email);

-- name: InsertSignupSession :exec
INSERT INTO signup_sessions (id, email, code, expires_at)
VALUES (
	sqlc.arg(id),
	sqlc.arg(email),
	sqlc.arg(code),
	datetime('now', '+10 minutes')
);

-- name: FindActiveSignupSession :one
SELECT email, code, attempts
FROM signup_sessions
WHERE id = sqlc.arg(id)
	AND consumed_at IS NULL
	AND expires_at > datetime('now');

-- name: IncrementSignupSessionAttempt :execresult
UPDATE signup_sessions
SET attempts = attempts + 1
WHERE id = sqlc.arg(id)
	AND consumed_at IS NULL
	AND expires_at > datetime('now')
	AND attempts < 5;

-- name: ConsumeSignupSession :exec
UPDATE signup_sessions
SET consumed_at = datetime('now')
WHERE id = sqlc.arg(id);
