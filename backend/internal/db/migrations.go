package db

import "database/sql"

var schema = []string{
	`CREATE TABLE IF NOT EXISTS users (
		id            TEXT PRIMARY KEY,
		email         TEXT NOT NULL UNIQUE,
		name          TEXT NOT NULL DEFAULT '',
		password_hash TEXT NOT NULL,
		role          TEXT NOT NULL DEFAULT 'member',
		created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);`,

	`CREATE TABLE IF NOT EXISTS projects (
		id                       TEXT PRIMARY KEY,
		user_id                  TEXT NOT NULL,
		name                     TEXT NOT NULL,
		slug                     TEXT NOT NULL UNIQUE,
		platform                 TEXT NOT NULL DEFAULT 'javascript',
		public_key               TEXT NOT NULL UNIQUE,
		notification_channel_ids TEXT NOT NULL DEFAULT '[]',
		created_at               DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`,
	`CREATE INDEX IF NOT EXISTS idx_projects_user ON projects(user_id);`,
	`CREATE INDEX IF NOT EXISTS idx_projects_key  ON projects(public_key);`,

	`CREATE TABLE IF NOT EXISTS issues (
		id              TEXT PRIMARY KEY,
		project_id      TEXT NOT NULL,
		fingerprint     TEXT NOT NULL,
		title           TEXT NOT NULL,
		culprit         TEXT NOT NULL DEFAULT '',
		level           TEXT NOT NULL DEFAULT 'error',
		platform        TEXT NOT NULL DEFAULT '',
		status          TEXT NOT NULL DEFAULT 'unresolved',
		event_count     INTEGER NOT NULL DEFAULT 0,
		user_count      INTEGER NOT NULL DEFAULT 0,
		first_seen      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		last_seen       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		ai_explanation  TEXT NOT NULL DEFAULT '',
		ai_suggestion   TEXT NOT NULL DEFAULT '',
		ai_generated_at DATETIME,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
	);`,
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_issues_fp ON issues(project_id, fingerprint);`,
	`CREATE INDEX IF NOT EXISTS idx_issues_status_seen ON issues(project_id, status, last_seen DESC);`,

	`CREATE TABLE IF NOT EXISTS events (
		id           TEXT PRIMARY KEY,
		project_id   TEXT NOT NULL,
		issue_id     TEXT NOT NULL,
		fingerprint  TEXT NOT NULL,
		platform     TEXT NOT NULL DEFAULT '',
		release      TEXT NOT NULL DEFAULT '',
		environment  TEXT NOT NULL DEFAULT '',
		level        TEXT NOT NULL DEFAULT 'error',
		message      TEXT NOT NULL DEFAULT '',
		exception    TEXT NOT NULL DEFAULT '{}',
		stack_trace  TEXT NOT NULL DEFAULT '[]',
		breadcrumbs  TEXT NOT NULL DEFAULT '[]',
		tags         TEXT NOT NULL DEFAULT '{}',
		extra        TEXT NOT NULL DEFAULT '{}',
		user_payload TEXT NOT NULL DEFAULT '{}',
		received_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		occurred_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
		FOREIGN KEY (issue_id) REFERENCES issues(id) ON DELETE CASCADE
	);`,
	`CREATE INDEX IF NOT EXISTS idx_events_issue_time ON events(issue_id, occurred_at DESC);`,
	`CREATE INDEX IF NOT EXISTS idx_events_project_time ON events(project_id, occurred_at DESC);`,

	`CREATE TABLE IF NOT EXISTS notification_channels (
		id         TEXT PRIMARY KEY,
		user_id    TEXT NOT NULL,
		name       TEXT NOT NULL,
		type       TEXT NOT NULL,
		config     TEXT NOT NULL DEFAULT '{}',
		is_active  INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`,
}

func Migrate(db *sql.DB) error {
	for _, stmt := range schema {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}
