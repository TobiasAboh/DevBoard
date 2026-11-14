package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"toodle/internal/project"
)

// SaveProject inserts or updates a project and its technological metadata.
func (db *DB) SaveProject(p *project.Project, info *project.ProjectInfo) error {
	var langs, frameworks, buildTools, pms, deps, configs string

	if info != nil {
		if b, err := json.Marshal(info.Languages); err == nil {
			langs = string(b)
		}
		if b, err := json.Marshal(info.Frameworks); err == nil {
			frameworks = string(b)
		}
		if b, err := json.Marshal(info.BuildTools); err == nil {
			buildTools = string(b)
		}
		if b, err := json.Marshal(info.PackageManagers); err == nil {
			pms = string(b)
		}
		if b, err := json.Marshal(info.Dependencies); err == nil {
			deps = string(b)
		}
		if b, err := json.Marshal(info.ConfigFiles); err == nil {
			configs = string(b)
		}
	}

	query := `
	INSERT INTO projects (
		id, name, root_path, languages, frameworks, build_tools,
		package_managers, dependencies, config_files, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		name = excluded.name,
		root_path = excluded.root_path,
		languages = excluded.languages,
		frameworks = excluded.frameworks,
		build_tools = excluded.build_tools,
		package_managers = excluded.package_managers,
		dependencies = excluded.dependencies,
		config_files = excluded.config_files,
		updated_at = excluded.updated_at;
	`

	now := time.Now()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	p.UpdatedAt = now

	_, err := db.conn.Exec(
		query,
		p.ID, p.Name, p.RootPath, langs, frameworks, buildTools,
		pms, deps, configs, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to save project: %w", err)
	}

	return nil
}

// GetProject retrieves a project and its metadata by ID.
func (db *DB) GetProject(id string) (*project.Project, *project.ProjectInfo, error) {
	query := `
	SELECT id, name, root_path, languages, frameworks, build_tools,
	       package_managers, dependencies, config_files, created_at, updated_at
	FROM projects WHERE id = ?;
	`

	var p project.Project
	var info project.ProjectInfo
	var langs, frameworks, buildTools, pms, deps, configs sql.NullString

	err := db.conn.QueryRow(query, id).Scan(
		&p.ID, &p.Name, &p.RootPath, &langs, &frameworks, &buildTools,
		&pms, &deps, &configs, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, nil
		}
		return nil, nil, fmt.Errorf("failed to get project %s: %w", id, err)
	}

	info.Name = p.Name
	info.RootPath = p.RootPath

	if langs.Valid {
		_ = json.Unmarshal([]byte(langs.String), &info.Languages)
	}
	if frameworks.Valid {
		_ = json.Unmarshal([]byte(frameworks.String), &info.Frameworks)
	}
	if buildTools.Valid {
		_ = json.Unmarshal([]byte(buildTools.String), &info.BuildTools)
	}
	if pms.Valid {
		_ = json.Unmarshal([]byte(pms.String), &info.PackageManagers)
	}
	if deps.Valid {
		_ = json.Unmarshal([]byte(deps.String), &info.Dependencies)
	}
	if configs.Valid {
		_ = json.Unmarshal([]byte(configs.String), &info.ConfigFiles)
	}

	return &p, &info, nil
}

// GetProjectByPath retrieves a project by its root directory path.
func (db *DB) GetProjectByPath(rootPath string) (*project.Project, error) {
	query := `SELECT id, name, root_path, created_at, updated_at FROM projects WHERE root_path = ?;`

	var p project.Project
	err := db.conn.QueryRow(query, rootPath).Scan(
		&p.ID, &p.Name, &p.RootPath, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get project by path %s: %w", rootPath, err)
	}
	return &p, nil
}

// ListProjects returns all registered projects.
func (db *DB) ListProjects() ([]project.Project, error) {
	query := `SELECT id, name, root_path, created_at, updated_at FROM projects ORDER BY updated_at DESC;`

	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to list projects: %w", err)
	}
	defer rows.Close()

	var projects []project.Project
	for rows.Next() {
		var p project.Project
		if err := rows.Scan(&p.ID, &p.Name, &p.RootPath, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan project row: %w", err)
		}
		projects = append(projects, p)
	}

	return projects, rows.Err()
}

// DeleteProject deletes a project and cascades deletion to files, symbols, and tasks.
func (db *DB) DeleteProject(id string) error {
	_, err := db.conn.Exec(`DELETE FROM projects WHERE id = ?;`, id)
	if err != nil {
		return fmt.Errorf("failed to delete project %s: %w", id, err)
	}
	return nil
}
