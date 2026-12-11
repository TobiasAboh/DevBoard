package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// DB wraps a SQLite database handle and provides persistence operations.
type DB struct {
	conn *sql.DB
}

// Open initializes or connects to a SQLite database at the given path.
// If the path is ":memory:", an in-memory database is used.
func Open(dbPath string) (*DB, error) {
	if dbPath != ":memory:" {
		dir := filepath.Dir(dbPath)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("failed to create database directory: %w", err)
		}
	}

	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite database at %s: %w", dbPath, err)
	}

	// Configure connection pragmas for performance and data integrity
	pragmas := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA foreign_keys = ON;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA synchronous = NORMAL;",
	}

	for _, p := range pragmas {
		if _, err := conn.Exec(p); err != nil {
			conn.Close()
			return nil, fmt.Errorf("failed to set pragma %q: %w", p, err)
		}
	}

	db := &DB{conn: conn}
	if err := db.Migrate(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to run database migrations: %w", err)
	}

	return db, nil
}

// Close closes the underlying database connection.
func (db *DB) Close() error {
	return db.conn.Close()
}

// Conn returns the raw sql.DB handle.
func (db *DB) Conn() *sql.DB {
	return db.conn
}

// Migrate executes initial schema creation and migrations.
func (db *DB) Migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS projects (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		root_path TEXT NOT NULL UNIQUE,
		languages TEXT,
		frameworks TEXT,
		build_tools TEXT,
		package_managers TEXT,
		dependencies TEXT,
		config_files TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS project_files (
		id TEXT PRIMARY KEY,
		project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
		path TEXT NOT NULL,
		name TEXT NOT NULL,
		extension TEXT,
		size INTEGER NOT NULL,
		content_hash TEXT,
		hash_skipped BOOLEAN NOT NULL DEFAULT 0,
		last_modified DATETIME NOT NULL,
		UNIQUE(project_id, path)
	);

	CREATE TABLE IF NOT EXISTS symbols (
		id TEXT PRIMARY KEY,
		project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
		file_path TEXT NOT NULL,
		name TEXT NOT NULL,
		kind TEXT NOT NULL,
		start_line INTEGER NOT NULL,
		end_line INTEGER NOT NULL,
		start_col INTEGER NOT NULL,
		end_col INTEGER NOT NULL,
		signature TEXT,
		docstring TEXT,
		container TEXT,
		is_exported BOOLEAN NOT NULL DEFAULT 0
	);

	CREATE INDEX IF NOT EXISTS idx_symbols_project_name ON symbols(project_id, name);
	CREATE INDEX IF NOT EXISTS idx_symbols_project_file ON symbols(project_id, file_path);
	CREATE INDEX IF NOT EXISTS idx_symbols_project_kind ON symbols(project_id, kind);

	CREATE TABLE IF NOT EXISTS tasks (
		id TEXT PRIMARY KEY,
		project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
		title TEXT NOT NULL,
		description TEXT,
		status TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_tasks_project ON tasks(project_id);
	CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(project_id, status);

	CREATE TABLE IF NOT EXISTS task_context (
		id TEXT PRIMARY KEY,
		task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
		file_path TEXT NOT NULL,
		symbol_name TEXT,
		relevance_reason TEXT,
		snippet TEXT
	);

	CREATE INDEX IF NOT EXISTS idx_task_context_task ON task_context(task_id);

	CREATE TABLE IF NOT EXISTS verification_rules (
		id TEXT PRIMARY KEY,
		task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
		rule_type TEXT NOT NULL,
		command TEXT NOT NULL,
		expected_output TEXT,
		status TEXT NOT NULL,
		last_run_at DATETIME
	);

	CREATE INDEX IF NOT EXISTS idx_verification_rules_task ON verification_rules(task_id);

	CREATE TABLE IF NOT EXISTS settings (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL,
		updated_at DATETIME NOT NULL
	);
	`

	_, err := db.conn.Exec(schema)
	return err
}
