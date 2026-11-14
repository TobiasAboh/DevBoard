package indexer

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"toodle/internal/project"
)

// ProjectIndex manages the in-memory symbol index for an entire project.
// It is thread-safe for concurrent queries and updates.
type ProjectIndex struct {
	mu       sync.RWMutex
	registry *Registry

	// Primary index: filePath -> FileIndex
	files map[string]*FileIndex

	// Fast lookup indexes
	byName  map[string][]Symbol     // lowercase name -> symbols
	byKind  map[SymbolKind][]Symbol // kind -> symbols
	imports map[string][]string     // importPath -> list of filePaths that import it
}

// NewProjectIndex creates an empty ProjectIndex with the default parser registry.
func NewProjectIndex() *ProjectIndex {
	return &ProjectIndex{
		registry: NewDefaultRegistry(),
		files:    make(map[string]*FileIndex),
		byName:   make(map[string][]Symbol),
		byKind:   make(map[SymbolKind][]Symbol),
		imports:  make(map[string][]string),
	}
}

// IndexProject processes a list of project files discovered by the project scanner.
// Files that have not changed (matching ContentHash) are skipped automatically.
func (idx *ProjectIndex) IndexProject(root string, files []project.ProjectFile) error {
	for _, f := range files {
		// Only parse supported code files with valid content
		if f.HashSkipped || !idx.registry.CanParse(f.Path) {
			continue
		}

		fullPath := filepath.Join(root, filepath.FromSlash(f.Path))
		content, err := os.ReadFile(fullPath)
		if err != nil {
			// Skip unreadable files gracefully
			continue
		}

		if err := idx.UpdateFile(f.Path, content, f.ContentHash); err != nil {
			return fmt.Errorf("failed to index file %s: %w", f.Path, err)
		}
	}
	return nil
}

// UpdateFile incrementally indexes or re-indexes a single file.
// If the content hash matches the cached hash, parsing is skipped.
func (idx *ProjectIndex) UpdateFile(filePath string, content []byte, contentHash string) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	// 1. Check if the file is already up to date
	if existing, exists := idx.files[filePath]; exists {
		if contentHash != "" && existing.ContentHash == contentHash {
			return nil // No change, skip parsing
		}
		// Remove stale entries from secondary indexes before re-indexing
		idx.removeFileIndicesLocked(filePath)
	}

	// 2. Parse the file
	fileIndex, err := idx.registry.Parse(filePath, content)
	if err != nil {
		return err
	}
	if fileIndex == nil {
		return nil
	}
	fileIndex.ContentHash = contentHash

	// 3. Insert into primary and secondary indexes
	idx.addFileIndexLocked(fileIndex)

	return nil
}

// RemoveFile removes a file and all its associated symbols from the index.
func (idx *ProjectIndex) RemoveFile(filePath string) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	if _, exists := idx.files[filePath]; !exists {
		return nil
	}

	idx.removeFileIndicesLocked(filePath)
	delete(idx.files, filePath)
	return nil
}

// addFileIndexLocked adds a parsed FileIndex into in-memory maps (must hold lock).
func (idx *ProjectIndex) addFileIndexLocked(fi *FileIndex) {
	idx.files[fi.FilePath] = fi

	for _, sym := range fi.Symbols {
		nameKey := strings.ToLower(sym.Name)
		idx.byName[nameKey] = append(idx.byName[nameKey], sym)
		idx.byKind[sym.Kind] = append(idx.byKind[sym.Kind], sym)
	}

	for _, imp := range fi.Imports {
		idx.imports[imp] = append(idx.imports[imp], fi.FilePath)
	}
}

// removeFileIndicesLocked purges symbols and imports of a file from secondary lookup maps (must hold lock).
func (idx *ProjectIndex) removeFileIndicesLocked(filePath string) {
	fi, exists := idx.files[filePath]
	if !exists {
		return
	}

	// Purge from byName
	for _, sym := range fi.Symbols {
		nameKey := strings.ToLower(sym.Name)
		filtered := make([]Symbol, 0, len(idx.byName[nameKey]))
		for _, s := range idx.byName[nameKey] {
			if s.FilePath != filePath {
				filtered = append(filtered, s)
			}
		}
		if len(filtered) > 0 {
			idx.byName[nameKey] = filtered
		} else {
			delete(idx.byName, nameKey)
		}

		// Purge from byKind
		kindFiltered := make([]Symbol, 0, len(idx.byKind[sym.Kind]))
		for _, s := range idx.byKind[sym.Kind] {
			if s.FilePath != filePath {
				kindFiltered = append(kindFiltered, s)
			}
		}
		if len(kindFiltered) > 0 {
			idx.byKind[sym.Kind] = kindFiltered
		} else {
			delete(idx.byKind, sym.Kind)
		}
	}

	// Purge from imports
	for _, imp := range fi.Imports {
		var impFiltered []string
		for _, fp := range idx.imports[imp] {
			if fp != filePath {
				impFiltered = append(impFiltered, fp)
			}
		}
		if len(impFiltered) > 0 {
			idx.imports[imp] = impFiltered
		} else {
			delete(idx.imports, imp)
		}
	}
}

// ---------------------------------------------------------------------------
// Query and Search Methods
// ---------------------------------------------------------------------------

// GetFileIndex returns the FileIndex for a specific relative file path.
func (idx *ProjectIndex) GetFileIndex(filePath string) (*FileIndex, bool) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	fi, exists := idx.files[filePath]
	return fi, exists
}

// GetSymbolsByName performs an exact case-insensitive lookup for symbols by name.
func (idx *ProjectIndex) GetSymbolsByName(name string) []Symbol {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	symbols := idx.byName[strings.ToLower(name)]
	result := make([]Symbol, len(symbols))
	copy(result, symbols)
	return result
}

// GetSymbolsByKind returns all symbols matching a given kind (functions, structs, etc.).
func (idx *ProjectIndex) GetSymbolsByKind(kind SymbolKind) []Symbol {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	symbols := idx.byKind[kind]
	result := make([]Symbol, len(symbols))
	copy(result, symbols)
	return result
}

// GetFilesImporting returns all file paths that import the given package path.
func (idx *ProjectIndex) GetFilesImporting(importPath string) []string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	paths := idx.imports[importPath]
	result := make([]string, len(paths))
	copy(result, paths)
	return result
}

// GetAllSymbols returns all indexed symbols across the entire project.
func (idx *ProjectIndex) GetAllSymbols() []Symbol {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	var all []Symbol
	for _, fi := range idx.files {
		all = append(all, fi.Symbols...)
	}
	return all
}

// SearchSymbols searches for symbols whose name, container, signature, or docstring
// matches the query string. Results are ranked by relevance (exact match first,
// prefix match second, substring match third) and limited by the limit parameter.
func (idx *ProjectIndex) SearchSymbols(query string, limit int) []Symbol {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil
	}

	type match struct {
		symbol Symbol
		score  int
	}

	var matches []match

	for _, fi := range idx.files {
		for _, s := range fi.Symbols {
			nameLower := strings.ToLower(s.Name)
			sigLower := strings.ToLower(s.Signature)
			docLower := strings.ToLower(s.Docstring)
			containerLower := strings.ToLower(s.Container)

			score := 0

			switch {
			case nameLower == q:
				score = 100 // Exact name match
			case strings.HasPrefix(nameLower, q):
				score = 75 // Prefix name match
			case strings.Contains(nameLower, q):
				score = 50 // Substring name match
			case containerLower != "" && strings.Contains(containerLower, q):
				score = 30 // Container match
			case strings.Contains(sigLower, q):
				score = 20 // Signature match
			case strings.Contains(docLower, q):
				score = 10 // Docstring match
			}

			if score > 0 {
				matches = append(matches, match{symbol: s, score: score})
			}
		}
	}

	// Sort by score descending, then by name ascending
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		return matches[i].symbol.Name < matches[j].symbol.Name
	})

	maxResults := len(matches)
	if limit > 0 && limit < maxResults {
		maxResults = limit
	}

	result := make([]Symbol, maxResults)
	for i := 0; i < maxResults; i++ {
		result[i] = matches[i].symbol
	}

	return result
}

// TotalFiles returns the number of indexed files.
func (idx *ProjectIndex) TotalFiles() int {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return len(idx.files)
}

// TotalSymbols returns the total number of indexed symbols.
func (idx *ProjectIndex) TotalSymbols() int {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	count := 0
	for _, fi := range idx.files {
		count += len(fi.Symbols)
	}
	return count
}
