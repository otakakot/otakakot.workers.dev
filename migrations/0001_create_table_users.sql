CREATE TABLE IF NOT EXISTS users (
	id TEXT PRIMARY KEY,
	email TEXT NOT NULL UNIQUE,
	hashed_password TEXT NULL,
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
);
