package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// CreateTask inserts a new task record.
func (db *DB) CreateTask(t *Task) error {
	now := time.Now()
	if t.CreatedAt.IsZero() {
		t.CreatedAt = now
	}
	t.UpdatedAt = now

	query := `
	INSERT INTO tasks (id, project_id, title, description, status, created_at, updated_at)
	VALUES (?, ?, ?, ?, ?, ?, ?);
	`
	_, err := db.conn.Exec(
		query, t.ID, t.ProjectID, t.Title, t.Description, string(t.Status), t.CreatedAt, t.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create task %s: %w", t.ID, err)
	}
	return nil
}

// GetTask retrieves a task by its ID.
func (db *DB) GetTask(id string) (*Task, error) {
	query := `
	SELECT id, project_id, title, description, status, created_at, updated_at
	FROM tasks WHERE id = ?;
	`
	var t Task
	var statusStr string
	var desc sql.NullString

	err := db.conn.QueryRow(query, id).Scan(
		&t.ID, &t.ProjectID, &t.Title, &desc, &statusStr, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get task %s: %w", id, err)
	}

	t.Status = TaskStatus(statusStr)
	if desc.Valid {
		t.Description = desc.String
	}

	return &t, nil
}

// ListTasks returns all tasks for a given project.
func (db *DB) ListTasks(projectID string) ([]*Task, error) {
	query := `
	SELECT id, project_id, title, description, status, created_at, updated_at
	FROM tasks WHERE project_id = ? ORDER BY created_at DESC;
	`
	rows, err := db.conn.Query(query, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks for project %s: %w", projectID, err)
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		var t Task
		var statusStr string
		var desc sql.NullString

		err := rows.Scan(
			&t.ID, &t.ProjectID, &t.Title, &desc, &statusStr, &t.CreatedAt, &t.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan task row: %w", err)
		}

		t.Status = TaskStatus(statusStr)
		if desc.Valid {
			t.Description = desc.String
		}

		tasks = append(tasks, &t)
	}

	return tasks, rows.Err()
}

// UpdateTask updates the title, description, status, and updated_at timestamp of a task.
func (db *DB) UpdateTask(t *Task) error {
	t.UpdatedAt = time.Now()
	query := `
	UPDATE tasks SET title = ?, description = ?, status = ?, updated_at = ?
	WHERE id = ?;
	`
	res, err := db.conn.Exec(query, t.Title, t.Description, string(t.Status), t.UpdatedAt, t.ID)
	if err != nil {
		return fmt.Errorf("failed to update task %s: %w", t.ID, err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("task %s not found", t.ID)
	}

	return nil
}

// DeleteTask removes a task and its associated context and verification rules.
func (db *DB) DeleteTask(id string) error {
	_, err := db.conn.Exec(`DELETE FROM tasks WHERE id = ?;`, id)
	if err != nil {
		return fmt.Errorf("failed to delete task %s: %w", id, err)
	}
	return nil
}

// SaveTaskContext records a code reference or context snippet relevant to a task.
func (db *DB) SaveTaskContext(tc *TaskContext) error {
	query := `
	INSERT INTO task_context (id, task_id, file_path, symbol_name, relevance_reason, snippet)
	VALUES (?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		file_path = excluded.file_path,
		symbol_name = excluded.symbol_name,
		relevance_reason = excluded.relevance_reason,
		snippet = excluded.snippet;
	`
	_, err := db.conn.Exec(
		query, tc.ID, tc.TaskID, tc.FilePath, tc.SymbolName, tc.RelevanceReason, tc.Snippet,
	)
	if err != nil {
		return fmt.Errorf("failed to save task context %s: %w", tc.ID, err)
	}
	return nil
}

// GetTaskContext retrieves all context items linked to a task.
func (db *DB) GetTaskContext(taskID string) ([]*TaskContext, error) {
	query := `
	SELECT id, task_id, file_path, symbol_name, relevance_reason, snippet
	FROM task_context WHERE task_id = ?;
	`
	rows, err := db.conn.Query(query, taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get context for task %s: %w", taskID, err)
	}
	defer rows.Close()

	var contexts []*TaskContext
	for rows.Next() {
		var tc TaskContext
		var sym, reason, snippet sql.NullString

		err := rows.Scan(
			&tc.ID, &tc.TaskID, &tc.FilePath, &sym, &reason, &snippet,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan task context: %w", err)
		}

		if sym.Valid {
			tc.SymbolName = sym.String
		}
		if reason.Valid {
			tc.RelevanceReason = reason.String
		}
		if snippet.Valid {
			tc.Snippet = snippet.String
		}

		contexts = append(contexts, &tc)
	}

	return contexts, rows.Err()
}

// SaveVerificationRule creates or updates a verification rule for a task.
func (db *DB) SaveVerificationRule(vr *VerificationRule) error {
	query := `
	INSERT INTO verification_rules (id, task_id, rule_type, command, expected_output, status, last_run_at)
	VALUES (?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		rule_type = excluded.rule_type,
		command = excluded.command,
		expected_output = excluded.expected_output,
		status = excluded.status,
		last_run_at = excluded.last_run_at;
	`
	_, err := db.conn.Exec(
		query, vr.ID, vr.TaskID, vr.RuleType, vr.Command, vr.ExpectedOutput, string(vr.Status), vr.LastRunAt,
	)
	if err != nil {
		return fmt.Errorf("failed to save verification rule %s: %w", vr.ID, err)
	}
	return nil
}

// GetVerificationRules retrieves all verification rules defined for a task.
func (db *DB) GetVerificationRules(taskID string) ([]*VerificationRule, error) {
	query := `
	SELECT id, task_id, rule_type, command, expected_output, status, last_run_at
	FROM verification_rules WHERE task_id = ?;
	`
	rows, err := db.conn.Query(query, taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get verification rules for task %s: %w", taskID, err)
	}
	defer rows.Close()

	var rules []*VerificationRule
	for rows.Next() {
		var vr VerificationRule
		var statusStr string
		var expected sql.NullString
		var lastRun sql.NullTime

		err := rows.Scan(
			&vr.ID, &vr.TaskID, &vr.RuleType, &vr.Command, &expected, &statusStr, &lastRun,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan verification rule: %w", err)
		}

		vr.Status = VerificationStatus(statusStr)
		if expected.Valid {
			vr.ExpectedOutput = expected.String
		}
		if lastRun.Valid {
			vr.LastRunAt = &lastRun.Time
		}

		rules = append(rules, &vr)
	}

	return rules, rows.Err()
}

// UpdateVerificationRule updates the execution status and timestamp of a rule.
func (db *DB) UpdateVerificationRule(vr *VerificationRule) error {
	query := `UPDATE verification_rules SET status = ?, last_run_at = ? WHERE id = ?;`
	_, err := db.conn.Exec(query, string(vr.Status), vr.LastRunAt, vr.ID)
	if err != nil {
		return fmt.Errorf("failed to update verification rule %s: %w", vr.ID, err)
	}
	return nil
}
