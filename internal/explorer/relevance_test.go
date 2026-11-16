package explorer

import (
	"os"
	"reflect"
	"testing"

	"toodle/internal/indexer"
)

func TestExtractRelevantText(t *testing.T) {
	text := "Implement caching in `HashFile` for internal/project/scanner.go and update task_id and MAX_SIZE"
	res := ExtractRelevantText(text)

	// File hints
	if len(res.FileHints) != 1 || res.FileHints[0] != "internal/project/scanner.go" {
		t.Errorf("expected file hint 'internal/project/scanner.go', got %v", res.FileHints)
	}

	// Exact names (camelCase, PascalCase, snake_case, UPPERCASE)
	expectedNames := []string{"HashFile", "task_id", "MAX_SIZE"}
	for _, exp := range expectedNames {
		found := false
		for _, act := range res.ExactNames {
			if act == exp {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected exact name %q in %v", exp, res.ExactNames)
		}
	}

	// Quoted code
	if len(res.QuotedCode) != 1 || res.QuotedCode[0] != "HashFile" {
		t.Errorf("expected quoted code 'HashFile', got %v", res.QuotedCode)
	}
}

func TestSplitIdentifier(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"HashFile", []string{"hash", "file"}},
		{"task_id", []string{"task", "id"}},
		{"MAX_FILE_SIZE", []string{"max", "file", "size"}},
		{"parseGoMod", []string{"parse", "go", "mod"}},
		{"simple", []string{"simple"}},
		{"__init__", []string{"init"}},
	}

	for _, tt := range tests {
		got := SplitIdentifier(tt.input)
		if !reflect.DeepEqual(got, tt.expected) {
			t.Errorf("SplitIdentifier(%q) = %v, expected %v", tt.input, got, tt.expected)
		}
	}
}

func TestFilterAndDecompound(t *testing.T) {
	raw := []string{"Add", "caching", "to", "HashFile", "in", "scanner.go", "and", "so", "we", "don", "t", "fail"}
	got := FilterAndDecompound(raw)

	// Verify stopwords were filtered out
	for _, word := range got {
		if IsStopWord(word) {
			t.Errorf("stopword %q should have been filtered out", word)
		}
		if len(word) <= 1 {
			t.Errorf("single letter fragment %q should have been filtered out", word)
		}
	}

	// Verify deduplication
	seen := make(map[string]bool)
	for _, w := range got {
		if seen[w] {
			t.Errorf("duplicate concept found: %q", w)
		}
		seen[w] = true
	}
}

func TestAnalyzeTask(t *testing.T) {
	title := "Add caching to `HashFile` in internal/project/scanner.go"
	desc := "Update task_id so we avoid rehashing files"

	res := AnalyzeTask(title, desc)

	// Verify weights map is allocated and populated
	if res.Weights == nil {
		t.Fatal("expected Weights map to be non-nil")
	}

	// File hint should have weight 10
	if w := res.Weights["internal/project/scanner.go"]; w != 10 {
		t.Errorf("expected weight 10 for file hint, got %d", w)
	}

	// Quoted code should have weight 9
	if w := res.Weights["hashfile"]; w != 9 {
		t.Errorf("expected weight 9 for quoted code 'hashfile', got %d", w)
	}

	// Exact name 'task_id' should have weight 8
	if w := res.Weights["task_id"]; w != 8 {
		t.Errorf("expected weight 8 for exact name 'task_id', got %d", w)
	}

	// Sub-token 'hash' from HashFile should have weight 5 or higher
	if w := res.Weights["hash"]; w < 5 {
		t.Errorf("expected weight >= 5 for sub-token 'hash', got %d", w)
	}

	// Concept 'caching' should have weight 2
	if w := res.Weights["caching"]; w != 2 {
		t.Errorf("expected weight 2 for concept 'caching', got %d", w)
	}

	// Stopwords should NOT be in weights
	stopwordsToCheck := []string{"to", "in", "so", "we"}
	for _, sw := range stopwordsToCheck {
		if _, exists := res.Weights[sw]; exists {
			t.Errorf("stopword %q should not have a weight assigned", sw)
		}
	}

	// Concepts slice should be populated
	if len(res.Concepts) == 0 {
		t.Error("expected Concepts slice to be populated")
	}
}

func TestAnalyzeTask_EmptyInput(t *testing.T) {
	res := AnalyzeTask("", "")
	if res.Weights == nil {
		t.Fatal("expected non-nil weights for empty input")
	}
	if len(res.Weights) != 0 {
		t.Errorf("expected 0 weights for empty input, got %d", len(res.Weights))
	}
	if len(res.FileHints) != 0 {
		t.Errorf("expected 0 file hints, got %d", len(res.FileHints))
	}
}

func TestFindRelevantSymbols(t *testing.T) {
	idx := indexer.NewProjectIndex()
	scannerCode := `package scanner

// HashFile hashes a file on disk.
func HashFile(filePath string) (string, error) {
    return "", nil
}

func ScanProject() {}
`
	storageCode := `package storage

// SaveFiles batch saves file records.
func SaveFiles() error {
    return nil
}
`
	_ = idx.UpdateFile("internal/project/scanner.go", []byte(scannerCode), "v1")
	_ = idx.UpdateFile("internal/storage/files.go", []byte(storageCode), "v1")

	t.Run("ranking: exact name and file hint outranks concept match", func(t *testing.T) {
		q := AnalyzeTask("Add caching to HashFile in internal/project/scanner.go", "")
		results := FindRelevantSymbols(idx, q, 5)

		if len(results) == 0 {
			t.Fatal("expected results, got 0")
		}

		top := results[0]
		if top.Symbol.Name != "HashFile" {
			t.Errorf("expected top symbol to be HashFile, got %s", top.Symbol.Name)
		}
		if top.Score <= 30 {
			t.Errorf("expected top symbol score > 30 (exact name + file hint boost), got %d", top.Score)
		}
	})

	t.Run("task without file hints still finds symbols", func(t *testing.T) {
		q := AnalyzeTask("Optimize HashFile performance", "")
		results := FindRelevantSymbols(idx, q, 5)

		if len(results) == 0 {
			t.Fatal("expected results without file hints, got 0")
		}
		if results[0].Symbol.Name != "HashFile" {
			t.Errorf("expected HashFile, got %s", results[0].Symbol.Name)
		}
	})

	t.Run("limit parameter is respected", func(t *testing.T) {
		q := AnalyzeTask("Scan and hash files", "")
		results := FindRelevantSymbols(idx, q, 1)

		if len(results) != 1 {
			t.Errorf("expected exactly 1 result with limit=1, got %d", len(results))
		}
	})
}

func TestExtractSnippet(t *testing.T) {
	tempDir := t.TempDir()
	content := "line 1\nline 2\nline 3\nline 4\nline 5\n"
	testFile := tempDir + "/test.txt"
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Extract lines 2 to 3 with padding 0
	snippet, err := ExtractSnippet(tempDir, "test.txt", 2, 3, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "line 2\nline 3"
	if snippet != expected {
		t.Errorf("expected snippet %q, got %q", expected, snippet)
	}
}
