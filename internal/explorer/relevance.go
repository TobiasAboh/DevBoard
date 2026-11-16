package explorer

import (
	"regexp"
	"slices"
	"strings"
)

var (
	stopwords     = map[string]bool{"add": true, "fix": true, "implement": true, "update": true, "create": true, "remove": true, "change": true, "make": true, "support": true, "a": true, "an": true, "the": true, "in": true, "on": true, "at": true, "to": true, "for": true, "with": true, "and": true, "so": true, "we": true, "from": true, "by": true, "is": true, "it": true}
	caseSplit     = regexp.MustCompile(`([a-z0-9])([A-Z])`)
	fileHintExp   = regexp.MustCompile(`\b(?:[a-zA-Z0-9_\-\.]+/)*[a-zA-Z0-9_\-]+\.(?:go|ts|tsx|js|jsx|py|rs|java|json|md|yaml|yml|toml|sql|html|css)\b`)
	camelCaseExp  = regexp.MustCompile(`\b[a-zA-Z][a-z0-9]*(?:[A-Z][a-z0-9]*)+\b`)
	snakeCaseExp  = regexp.MustCompile(`\b[a-zA-Z0-9]+(?:_[a-zA-Z0-9]+)+\b`)
	quotedCodeExp = regexp.MustCompile("`([^`]+)`|\"([^\"]+)\"")
	rawTermsExp   = regexp.MustCompile(`\b[a-zA-Z0-9_]+\b`)
)

type ExtractedQuery struct {
	FileHints  []string
	ExactNames []string
	QuotedCode []string
	RawTerms   []string
	Concepts   []string
	Weights    map[string]int
}

func ExtractRelevantText(text string) ExtractedQuery {
	camelCaseMatches := camelCaseExp.FindAllString(text, -1)
	snakeCaseMatches := snakeCaseExp.FindAllString(text, -1)
	fileHintMatches := fileHintExp.FindAllString(text, -1)

	var quotedCodeMatches []string
	for _, m := range quotedCodeExp.FindAllStringSubmatch(text, -1) {
		if len(m) > 1 && m[1] != "" {
			quotedCodeMatches = append(quotedCodeMatches, m[1])
		} else if len(m) > 2 && m[2] != "" {
			quotedCodeMatches = append(quotedCodeMatches, m[2])
		}
	}

	rawTermsMatches := rawTermsExp.FindAllString(text, -1)

	return ExtractedQuery{
		FileHints:  fileHintMatches,
		ExactNames: append(camelCaseMatches, snakeCaseMatches...),
		QuotedCode: quotedCodeMatches,
		RawTerms:   rawTermsMatches,
	}
}

func SplitIdentifier(name string) []string {
	// originalName := name
	nameAsRune := []rune(name)
	indexes := caseSplit.FindAllStringIndex(name, -1)

	for index, idx := range indexes {
		nameAsRune = slices.Insert(nameAsRune, idx[0]+1+index, ' ')
	}
	newText := strings.ToLower(string(nameAsRune))
	withoutUnderscore := strings.ReplaceAll(newText, "_", " ")
	decompounded := strings.Fields(withoutUnderscore)

	return decompounded
}

func IsStopWord(word string) bool {
	isStopWord := stopwords[strings.ToLower(word)]
	return isStopWord
}

func FilterAndDecompound(terms []string) []string {
	seen := make(map[string]bool)
	var concepts []string
	for _, t := range terms {
		decompounded := SplitIdentifier(t)
		for _, word := range decompounded {
			if len(word) <= 1 || IsStopWord(word) || seen[word] {
				continue
			}
			concepts = append(concepts, word)
			seen[word] = true
		}
	}

	return concepts
}

func AnalyzeTask(title, description string) ExtractedQuery {
	fullText := strings.TrimSpace(title + " " + description)
	extracted := ExtractRelevantText(fullText)
	extracted.Concepts = FilterAndDecompound(extracted.RawTerms)
	extracted.Weights = make(map[string]int)

	setWeights := func(token string, weight int) {
		key := strings.ToLower(token)
		if current, exists := extracted.Weights[key]; !exists || weight > current {
			extracted.Weights[key] = weight
		}
	}

	for _, file := range extracted.FileHints {
		setWeights(file, 10)
	}
	for _, code := range extracted.QuotedCode {
		setWeights(code, 9)
	}
	for _, name := range extracted.ExactNames {
		setWeights(name, 8)
		for _, part := range SplitIdentifier(name) {
			if !IsStopWord(part) && len(part) > 1 {
				setWeights(part, 5)
			}
		}
	}
	for _, concept := range extracted.Concepts {
		setWeights(concept, 2)
	}

	return extracted
}
