-- name: InsertPasskey :execresult
INSERT INTO passkeys (id, user_id, credential_id, credential, name)
VALUES (
	sqlc.arg(id),
	sqlc.arg(user_id),
	sqlc.arg(credential_id),
	sqlc.arg(credential),
	sqlc.arg(name)
)
ON CONFLICT(credential_id) DO NOTHING;

-- name: FindPasskeyByID :one
SELECT
	id,
	credential_id,
	name,
	created_at,
	CAST(COALESCE(last_used_at, '') AS TEXT) AS last_used_at
FROM passkeys
WHERE id = sqlc.arg(id);

-- name: ListPasskeyCredentialsByUserID :many
SELECT credential
FROM passkeys
WHERE user_id = sqlc.arg(user_id)
ORDER BY created_at DESC;

-- name: ListPasskeysByUserID :many
SELECT
	id,
	credential_id,
	name,
	created_at,
	CAST(COALESCE(last_used_at, '') AS TEXT) AS last_used_at
FROM passkeys
WHERE user_id = sqlc.arg(user_id)
ORDER BY created_at DESC, id DESC;

-- name: DeletePasskeyByIDAndUserID :execresult
DELETE FROM passkeys
WHERE id = sqlc.arg(id)
	AND user_id = sqlc.arg(user_id);

-- name: FindPasskeyByCredentialID :one
SELECT
	id,
	user_id,
	credential
FROM passkeys
WHERE credential_id = sqlc.arg(credential_id);

-- name: UpdatePasskeyCredential :exec
UPDATE passkeys
SET
	credential = sqlc.arg(credential),
	last_used_at = datetime('now')
WHERE id = sqlc.arg(id);
