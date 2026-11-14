package storage

import (
	"database/sql"
	"errors"
	"fmt"

	"toodle/internal/project"
)

// SaveFiles batch-upserts file metadata records for a project in a single transaction.
func (db *DB) SaveFiles(projectID string, files []project.ProjectFile) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
	INSERT INTO project_files (
		id, project_id, path, name, extension, size, content_hash, hash_skipped, last_modified
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(project_id, path) DO UPDATE SET
		name = excluded.name,
		extension = excluded.extension,
		size = excluded.size,
		content_hash = excluded.content_hash,
		hash_skipped = excluded.hash_skipped,
		last_modified = excluded.last_modified;
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, f := range files {
		id := fmt.Sprintf("%s:%s", projectID, f.Path)
		_, err := stmt.Exec(
			id, projectID, f.Path, f.Name, f.Extension, f.Size,
			f.ContentHash, f.HashSkipped, f.LastModified,
		)
		if err != nil {
			return fmt.Errorf("failed to insert file %s: %w", f.Path, err)
		}
	}

	return tx.Commit()
}

// GetFiles retrieves all tracked file records for a project.
func (db *DB) GetFiles(projectID string) ([]project.ProjectFile, error) {
	query := `
	SELECT path, name, extension, size, content_hash, hash_skipped, last_modified
	FROM project_files WHERE project_id = ? ORDER BY path ASC;
	`

	rows, err := db.conn.Query(query, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to query files for project %s: %w", projectID, err)
	}
	defer rows.Close()

	var files []project.ProjectFile
	for rows.Next() {
		var f project.ProjectFile
		var hash sql.NullString
		var ext sql.NullString

		err := rows.Scan(
			&f.Path, &f.Name, &ext, &f.Size, &hash, &f.HashSkipped, &f.LastModified,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan file row: %w", err)
		}

		if hash.Valid {
			f.ContentHash = hash.String
		}
		if ext.Valid {
			f.Extension = ext.String
		}

		files = append(files, f)
	}

	return files, rows.Err()
}

// GetFile retrieves a single file record by project ID and relative path.
func (db *DB) GetFile(projectID, relPath string) (*project.ProjectFile, error) {
	query := `
	SELECT path, name, extension, size, content_hash, hash_skipped, last_modified
	FROM project_files WHERE project_id = ? AND path = ?;
	`

	var f project.ProjectFile
	var hash sql.NullString
	var ext sql.NullString

	err := db.conn.QueryRow(query, projectID, relPath).Scan(
		&f.Path, &f.Name, &ext, &f.Size, &hash, &f.HashSkipped, &f.LastModified,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get file %s in project %s: %w", relPath, projectID, err)
	}

	if hash.Valid {
		f.ContentHash = hash.String
	}
	if ext.Valid {
		f.Extension = ext.String
	}

	return &f, nil
}

// DeleteFile removes a file record from the project.
func (db *DB) DeleteFile(projectID, relPath string) error {
	_, err := db.conn.Exec(`DELETE FROM project_files WHERE project_id = ? AND path = ?;`, projectID, relPath)
	if err != nil {
		return fmt.Errorf("failed to delete file %s in project %s: %w", relPath, projectID, err)
	}
	return nil
}
