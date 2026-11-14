package indexer

import "time"

// SymbolKind represents the type of a code symbol.
type SymbolKind string

const (
	SymbolFunction  SymbolKind = "function"
	SymbolMethod    SymbolKind = "method"
	SymbolStruct    SymbolKind = "struct"
	SymbolInterface SymbolKind = "interface"
	SymbolClass     SymbolKind = "class"
	SymbolType      SymbolKind = "type"
	SymbolConstant  SymbolKind = "constant"
	SymbolVariable  SymbolKind = "variable"
)

// Symbol represents an individual code construct (function, struct, class, etc.).
type Symbol struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Kind       SymbolKind `json:"kind"`
	FilePath   string     `json:"filePath"`
	StartLine  int        `json:"startLine"`
	EndLine    int        `json:"endLine"`
	StartCol   int        `json:"startCol"`
	EndCol     int        `json:"endCol"`
	Signature  string     `json:"signature"`
	Docstring  string     `json:"docstring,omitempty"`
	Container  string     `json:"container,omitempty"`
	IsExported bool       `json:"isExported"`
}

// FileIndex holds all symbols and imports extracted from a single source file.
type FileIndex struct {
	FilePath    string    `json:"filePath"`
	ContentHash string    `json:"contentHash"`
	Language    string    `json:"language"`
	Symbols     []Symbol  `json:"symbols"`
	Imports     []string  `json:"imports"`
	ParsedAt    time.Time `json:"parsedAt"`
}
