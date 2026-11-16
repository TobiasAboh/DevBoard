package explorer

import (
	"fmt"

	"toodle/internal/indexer"
	"toodle/internal/storage"
)

// Explorer connects tasks to code symbols and retrieves relevant context.
type Explorer struct {
	db    *storage.DB
	index *indexer.ProjectIndex
}

// NewExplorer creates a new Explorer instance.
func NewExplorer(db *storage.DB, index *indexer.ProjectIndex) *Explorer {
	return &Explorer{
		db:    db,
		index: index,
	}
}

// ExploreTask analyzes a task, searches the index for matching symbols,
// extracts source code snippets, and persists the resulting task context.
func (e *Explorer) ExploreTask(projectRoot string, task *storage.Task, maxContext int) ([]*storage.TaskContext, error) {
	var taskContexts []*storage.TaskContext

	query := AnalyzeTask(task.Title, task.Description)
	symbols := FindRelevantSymbols(e.index, query, maxContext)

	for _, s := range symbols {
		snippet, err := ExtractSnippet(projectRoot, s.Symbol.FilePath, s.Symbol.StartLine, s.Symbol.EndLine, 2)
		if err != nil {
			snippet = fmt.Sprintf("// Note: could not extract snippet: %v", err)
		}

		tc := &storage.TaskContext{
			ID:              fmt.Sprintf("%s:%s", task.ID, s.Symbol.ID),
			TaskID:          task.ID,
			FilePath:        s.Symbol.FilePath,
			SymbolName:      s.Symbol.Name,
			RelevanceReason: s.Reason,
			Snippet:         snippet,
		}

		taskContexts = append(taskContexts, tc)

		if e.db != nil {
			if err := e.db.SaveTaskContext(tc); err != nil {
				return nil, fmt.Errorf("failed to save task context: %w", err)
			}
		}
	}

	return taskContexts, nil
}
