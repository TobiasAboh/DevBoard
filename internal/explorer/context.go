package explorer

import (
	// "path/filepath"
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"toodle/internal/indexer"
)

type ScoredSymbol struct {
	Symbol indexer.Symbol
	Score  int
	Reason string
}

func FindRelevantSymbols(index *indexer.ProjectIndex, query ExtractedQuery, limit int) []ScoredSymbol {
	cache := make(map[string]*ScoredSymbol)
	var scoredSymbols []ScoredSymbol
	for _, name := range query.ExactNames {
		symbols := index.GetSymbolsByName(name)
		score := query.Weights[strings.ToLower(name)] * 2
		if score == 0 {
			score = 16
		}

		for _, s := range symbols {
			if value, ok := cache[s.ID]; ok {
				value.Score += score
				value.Reason += "Exact symbol name match\n"
				continue
			}
			cache[s.ID] = &ScoredSymbol{Symbol: s, Score: score, Reason: "Exact symbol name match\n"}
		}
	}

	for _, concept := range query.Concepts {
		symbols := index.SearchSymbols(concept, -1)
		score := query.Weights[concept]
		if score == 0 {
			score = 2
		}
		for _, s := range symbols {
			if value, ok := cache[s.ID]; ok {
				value.Score += score
				value.Reason += "Concept match\n"
				continue
			}
			cache[s.ID] = &ScoredSymbol{Symbol: s, Score: score, Reason: "Concept match\n"}
		}
	}

	for _, s := range cache {
		for _, file := range query.FileHints {
			if strings.Contains(s.Symbol.FilePath, file) {
				score := query.Weights[file] * 3
				if score == 0 {
					score = 30
				}
				s.Score += score
				s.Reason += "Matches file hint\n"
			}
		}
		scoredSymbols = append(scoredSymbols, *s)
	}

	sort.Slice(scoredSymbols, func(i, j int) bool {
		return scoredSymbols[i].Score > scoredSymbols[j].Score
	})

	if 0 < limit && limit < len(scoredSymbols) {
		return scoredSymbols[:limit]
	}

	return scoredSymbols
}

func ExtractSnippet(projectRoot string, filePath string, startLine int, endLine int, padding int) (string, error) {
	if startLine < 1 {
		startLine = 1
	}
	if endLine < startLine {
		endLine = startLine
	}
	var codeLines []string
	var snippet string

	newStart := startLine - padding
	newEnd := endLine + padding
	if newStart < 1 {
		newStart = 1
	}

	fullpath := filepath.Join(projectRoot, filepath.FromSlash(filePath))
	file, err := os.Open(fullpath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineIndex := 1

	for scanner.Scan() {
		if newStart <= lineIndex && lineIndex <= newEnd {
			line := scanner.Text()
			codeLines = append(codeLines, line)
		}
		if lineIndex > newEnd {
			break
		}
		lineIndex++
	}

	snippet = strings.Join(codeLines, "\n")

	return snippet, nil
}
