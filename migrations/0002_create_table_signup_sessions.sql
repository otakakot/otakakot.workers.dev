CREATE TABLE IF NOT EXISTS signup_sessions (
	id TEXT PRIMARY KEY,
	email TEXT NOT NULL,
	code TEXT NOT NULL,
	expires_at TEXT NOT NULL,
	attempts INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL DEFAULT (datetime('now')),
	consumed_at TEXT
);

CREATE UNIQUE INDEX IF NOT EXISTS signup_sessions_active_email_idx
	ON signup_sessions(email)
	WHERE consumed_at IS NULL;

CREATE INDEX IF NOT EXISTS signup_sessions_email_idx
	ON signup_sessions(email);
