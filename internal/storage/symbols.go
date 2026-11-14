package storage

import (
	"database/sql"
	"fmt"
	"strings"

	"toodle/internal/indexer"
)

// SaveSymbols batch-inserts or updates symbol records for a project in a transaction.
func (db *DB) SaveSymbols(projectID string, symbols []indexer.Symbol) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
	INSERT INTO symbols (
		id, project_id, file_path, name, kind, start_line, end_line,
		start_col, end_col, signature, docstring, container, is_exported
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		name = excluded.name,
		kind = excluded.kind,
		start_line = excluded.start_line,
		end_line = excluded.end_line,
		start_col = excluded.start_col,
		end_col = excluded.end_col,
		signature = excluded.signature,
		docstring = excluded.docstring,
		container = excluded.container,
		is_exported = excluded.is_exported;
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, s := range symbols {
		id := fmt.Sprintf("%s:%s", projectID, s.ID)
		_, err := stmt.Exec(
			id, projectID, s.FilePath, s.Name, string(s.Kind),
			s.StartLine, s.EndLine, s.StartCol, s.EndCol,
			s.Signature, s.Docstring, s.Container, s.IsExported,
		)
		if err != nil {
			return fmt.Errorf("failed to insert symbol %s: %w", s.Name, err)
		}
	}

	return tx.Commit()
}

// GetSymbols retrieves all symbols belonging to a project.
func (db *DB) GetSymbols(projectID string) ([]indexer.Symbol, error) {
	query := `
	SELECT id, file_path, name, kind, start_line, end_line,
	       start_col, end_col, signature, docstring, container, is_exported
	FROM symbols WHERE project_id = ? ORDER BY file_path, start_line ASC;
	`
	return db.querySymbols(query, projectID)
}

// GetSymbolsByFile retrieves all symbols belonging to a specific file.
func (db *DB) GetSymbolsByFile(projectID, filePath string) ([]indexer.Symbol, error) {
	query := `
	SELECT id, file_path, name, kind, start_line, end_line,
	       start_col, end_col, signature, docstring, container, is_exported
	FROM symbols WHERE project_id = ? AND file_path = ? ORDER BY start_line ASC;
	`
	return db.querySymbols(query, projectID, filePath)
}

// GetSymbolsByName performs an exact case-insensitive lookup for symbols by name in a project.
func (db *DB) GetSymbolsByName(projectID, name string) ([]indexer.Symbol, error) {
	query := `
	SELECT id, file_path, name, kind, start_line, end_line,
	       start_col, end_col, signature, docstring, container, is_exported
	FROM symbols WHERE project_id = ? AND LOWER(name) = LOWER(?) ORDER BY file_path, start_line ASC;
	`
	return db.querySymbols(query, projectID, name)
}

// DeleteSymbolsByFile removes all symbols associated with a specific file (used on file update/deletion).
func (db *DB) DeleteSymbolsByFile(projectID, filePath string) error {
	_, err := db.conn.Exec(`DELETE FROM symbols WHERE project_id = ? AND file_path = ?;`, projectID, filePath)
	if err != nil {
		return fmt.Errorf("failed to delete symbols for file %s in project %s: %w", filePath, projectID, err)
	}
	return nil
}

// SearchSymbols searches for symbols matching a text query in their name, container, or signature.
func (db *DB) SearchSymbols(projectID, query string, limit int) ([]indexer.Symbol, error) {
	q := "%" + strings.ToLower(strings.TrimSpace(query)) + "%"
	sqlQuery := `
	SELECT id, file_path, name, kind, start_line, end_line,
	       start_col, end_col, signature, docstring, container, is_exported
	FROM symbols
	WHERE project_id = ? AND (
		LOWER(name) LIKE ? OR
		LOWER(container) LIKE ? OR
		LOWER(signature) LIKE ? OR
		LOWER(docstring) LIKE ?
	)
	ORDER BY
		CASE
			WHEN LOWER(name) = LOWER(?) THEN 1
			WHEN LOWER(name) LIKE ? THEN 2
			ELSE 3
		END,
		name ASC
	LIMIT ?;
	`

	prefixPattern := strings.ToLower(strings.TrimSpace(query)) + "%"
	exactQuery := strings.ToLower(strings.TrimSpace(query))

	if limit <= 0 {
		limit = 50
	}

	return db.querySymbols(sqlQuery, projectID, q, q, q, q, exactQuery, prefixPattern, limit)
}

func (db *DB) querySymbols(query string, args ...any) ([]indexer.Symbol, error) {
	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query symbols: %w", err)
	}
	defer rows.Close()

	var symbols []indexer.Symbol
	for rows.Next() {
		var s indexer.Symbol
		var kindStr string
		var sig, doc, container sql.NullString

		err := rows.Scan(
			&s.ID, &s.FilePath, &s.Name, &kindStr, &s.StartLine, &s.EndLine,
			&s.StartCol, &s.EndCol, &sig, &doc, &container, &s.IsExported,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan symbol row: %w", err)
		}

		s.Kind = indexer.SymbolKind(kindStr)
		if sig.Valid {
			s.Signature = sig.String
		}
		if doc.Valid {
			s.Docstring = doc.String
		}
		if container.Valid {
			s.Container = container.String
		}

		symbols = append(symbols, s)
	}

	return symbols, rows.Err()
}
