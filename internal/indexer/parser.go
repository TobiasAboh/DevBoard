package indexer

import (
	"bufio"
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Parser parses source file contents and extracts symbols.
type Parser interface {
	CanParse(filePath string) bool
	Parse(filePath string, content []byte) (*FileIndex, error)
}

// DefaultRegistry is the registry of supported language parsers.
type Registry struct {
	parsers []Parser
}

// NewDefaultRegistry creates a registry populated with Go, TypeScript/JS, and Python parsers.
func NewDefaultRegistry() *Registry {
	return &Registry{
		parsers: []Parser{
			&goParser{},
			&tsParser{},
			&pythonParser{},
		},
	}
}

// CanParse reports whether any registered parser can handle the given file.
func (r *Registry) CanParse(filePath string) bool {
	for _, p := range r.parsers {
		if p.CanParse(filePath) {
			return true
		}
	}
	return false
}

// Parse selects the appropriate parser for the file and extracts its symbols.
// Returns nil, nil if no registered parser handles the file type.
func (r *Registry) Parse(filePath string, content []byte) (*FileIndex, error) {
	for _, p := range r.parsers {
		if p.CanParse(filePath) {
			return p.Parse(filePath, content)
		}
	}

	return nil, nil
}

// ---------------------------------------------------------------------------
// Go Parser
// ---------------------------------------------------------------------------

type goParser struct{}

func (p *goParser) CanParse(filePath string) bool {
	return strings.ToLower(filepath.Ext(filePath)) == ".go"
}

func (p *goParser) Parse(filePath string, content []byte) (*FileIndex, error) {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filePath, content, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Go file %s: %w", filePath, err)
	}

	fileIndex := &FileIndex{
		FilePath: filePath,
		Language: "Go",
		ParsedAt: time.Now(),
	}

	// 1. Extract imports
	for _, imp := range node.Imports {
		if imp.Path != nil {
			importPath := strings.Trim(imp.Path.Value, `"`)
			fileIndex.Imports = append(fileIndex.Imports, importPath)
		}
	}

	// 2. Extract declarations
	for _, decl := range node.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			sym := p.extractFunc(fset, filePath, d, content)
			fileIndex.Symbols = append(fileIndex.Symbols, sym)

		case *ast.GenDecl:
			syms := p.extractGenDecl(fset, filePath, d, content)
			fileIndex.Symbols = append(fileIndex.Symbols, syms...)
		}
	}

	return fileIndex, nil
}

func (p *goParser) extractFunc(fset *token.FileSet, filePath string, fn *ast.FuncDecl, content []byte) Symbol {
	start := fset.Position(fn.Pos())
	end := fset.Position(fn.End())

	kind := SymbolFunction
	container := ""

	if fn.Recv != nil && len(fn.Recv.List) > 0 {
		kind = SymbolMethod
		container = extractReceiverTypeName(fn.Recv.List[0].Type)
	}

	name := fn.Name.Name
	id := fmt.Sprintf("%s:%s", filePath, name)
	if container != "" {
		id = fmt.Sprintf("%s:%s.%s", filePath, container, name)
	}

	sig := extractSignature(fset, fn, content)

	doc := ""
	if fn.Doc != nil {
		doc = strings.TrimSpace(fn.Doc.Text())
	}

	return Symbol{
		ID:         id,
		Name:       name,
		Kind:       kind,
		FilePath:   filePath,
		StartLine:  start.Line,
		EndLine:    end.Line,
		StartCol:   start.Column,
		EndCol:     end.Column,
		Signature:  sig,
		Docstring:  doc,
		Container:  container,
		IsExported: ast.IsExported(name),
	}
}

func (p *goParser) extractGenDecl(fset *token.FileSet, filePath string, decl *ast.GenDecl, content []byte) []Symbol {
	var symbols []Symbol

	for _, spec := range decl.Specs {
		switch s := spec.(type) {
		case *ast.TypeSpec:
			start := fset.Position(s.Pos())
			end := fset.Position(s.End())
			name := s.Name.Name

			kind := SymbolType
			switch s.Type.(type) {
			case *ast.StructType:
				kind = SymbolStruct
			case *ast.InterfaceType:
				kind = SymbolInterface
			}

			doc := ""
			if s.Doc != nil {
				doc = strings.TrimSpace(s.Doc.Text())
			} else if decl.Doc != nil {
				doc = strings.TrimSpace(decl.Doc.Text())
			}

			var buf bytes.Buffer
			_ = printer.Fprint(&buf, fset, s)
			sig := fmt.Sprintf("type %s", buf.String())

			symbols = append(symbols, Symbol{
				ID:         fmt.Sprintf("%s:%s", filePath, name),
				Name:       name,
				Kind:       kind,
				FilePath:   filePath,
				StartLine:  start.Line,
				EndLine:    end.Line,
				StartCol:   start.Column,
				EndCol:     end.Column,
				Signature:  sig,
				Docstring:  doc,
				IsExported: ast.IsExported(name),
			})

		case *ast.ValueSpec:
			kind := SymbolVariable
			prefix := "var"
			if decl.Tok == token.CONST {
				kind = SymbolConstant
				prefix = "const"
			}

			doc := ""
			if s.Doc != nil {
				doc = strings.TrimSpace(s.Doc.Text())
			} else if decl.Doc != nil {
				doc = strings.TrimSpace(decl.Doc.Text())
			}

			for _, nameIdent := range s.Names {
				name := nameIdent.Name
				start := fset.Position(nameIdent.Pos())
				end := fset.Position(s.End())

				var buf bytes.Buffer
				_ = printer.Fprint(&buf, fset, s)

				symbols = append(symbols, Symbol{
					ID:         fmt.Sprintf("%s:%s", filePath, name),
					Name:       name,
					Kind:       kind,
					FilePath:   filePath,
					StartLine:  start.Line,
					EndLine:    end.Line,
					StartCol:   start.Column,
					EndCol:     end.Column,
					Signature:  fmt.Sprintf("%s %s", prefix, buf.String()),
					Docstring:  doc,
					IsExported: ast.IsExported(name),
				})
			}
		}
	}

	return symbols
}

func extractReceiverTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return extractReceiverTypeName(t.X)
	case *ast.IndexExpr:
		return extractReceiverTypeName(t.X)
	default:
		return ""
	}
}

func extractSignature(fset *token.FileSet, fn *ast.FuncDecl, content []byte) string {
	startPos := fset.Position(fn.Pos()).Offset
	var endOffset int

	if fn.Body != nil {
		endOffset = fset.Position(fn.Body.Pos()).Offset
	} else {
		endOffset = fset.Position(fn.End()).Offset
	}

	if startPos >= 0 && endOffset <= len(content) && startPos <= endOffset {
		sig := strings.TrimSpace(string(content[startPos:endOffset]))
		return strings.ReplaceAll(sig, "\n", " ")
	}

	var buf bytes.Buffer
	_ = printer.Fprint(&buf, fset, fn.Type)
	return fmt.Sprintf("func %s%s", fn.Name.Name, buf.String())
}

// ---------------------------------------------------------------------------
// TypeScript & JavaScript Parser
// ---------------------------------------------------------------------------

type tsParser struct{}

func (p *tsParser) CanParse(filePath string) bool {
	ext := strings.ToLower(filepath.Ext(filePath))
	return ext == ".ts" || ext == ".tsx" || ext == ".js" || ext == ".jsx" || ext == ".mjs" || ext == ".cjs"
}

var (
	tsImportRegex    = regexp.MustCompile(`^import\s+(?:(?:[\w*\s{},]+)\s+from\s+)?['"]([^'"]+)['"]`)
	tsFunctionRegex  = regexp.MustCompile(`^(?:export\s+(?:default\s+)?)?(?:async\s+)?function\s*([a-zA-Z0-9_$]+)\s*\(([^)]*)\)`)
	tsArrowFuncRegex = regexp.MustCompile(`^(?:export\s+)?(?:const|let|var)\s+([a-zA-Z0-9_$]+)\s*=\s*(?:async\s*)?\(([^)]*)\)\s*(?::\s*[^=]+)?\s*=>`)
	tsClassRegex     = regexp.MustCompile(`^(?:export\s+(?:default\s+)?)?(?:abstract\s+)?class\s+([a-zA-Z0-9_$]+)`)
	tsInterfaceRegex = regexp.MustCompile(`^(?:export\s+)?interface\s+([a-zA-Z0-9_$]+)`)
	tsTypeRegex      = regexp.MustCompile(`^(?:export\s+)?type\s+([a-zA-Z0-9_$]+)\s*=`)
	tsMethodRegex    = regexp.MustCompile(`^\s*(?:public\s+|private\s+|protected\s+)?(?:static\s+)?(?:async\s+)?([a-zA-Z0-9_$]+)\s*\(([^)]*)\)`)
)

func (p *tsParser) Parse(filePath string, content []byte) (*FileIndex, error) {
	lang := "JavaScript"
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext == ".ts" || ext == ".tsx" {
		lang = "TypeScript"
	}

	fileIndex := &FileIndex{
		FilePath: filePath,
		Language: lang,
		ParsedAt: time.Now(),
	}

	scanner := bufio.NewScanner(bytes.NewReader(content))
	lineNum := 0
	var recentComments []string
	var currentClass string

	for scanner.Scan() {
		lineNum++
		rawLine := scanner.Text()
		trimmed := strings.TrimSpace(rawLine)

		// Comments tracking
		if strings.HasPrefix(trimmed, "//") {
			comment := strings.TrimSpace(strings.TrimPrefix(trimmed, "//"))
			recentComments = append(recentComments, comment)
			continue
		}
		if strings.HasPrefix(trimmed, "/*") || strings.HasPrefix(trimmed, "*") {
			c := strings.Trim(trimmed, "/*")
			c = strings.TrimSpace(c)
			if c != "" {
				recentComments = append(recentComments, c)
			}
			continue
		}

		if trimmed == "" {
			recentComments = nil
			continue
		}

		doc := strings.Join(recentComments, "\n")

		// 1. Imports
		if m := tsImportRegex.FindStringSubmatch(trimmed); len(m) > 1 {
			fileIndex.Imports = append(fileIndex.Imports, m[1])
			recentComments = nil
			continue
		}

		isExported := strings.HasPrefix(trimmed, "export ")

		// 2. Class
		if m := tsClassRegex.FindStringSubmatch(trimmed); len(m) > 1 {
			name := m[1]
			currentClass = name
			fileIndex.Symbols = append(fileIndex.Symbols, Symbol{
				ID:         fmt.Sprintf("%s:%s", filePath, name),
				Name:       name,
				Kind:       SymbolClass,
				FilePath:   filePath,
				StartLine:  lineNum,
				EndLine:    lineNum,
				Signature:  trimmed,
				Docstring:  doc,
				IsExported: isExported,
			})
			recentComments = nil
			continue
		}

		// 3. Interface
		if m := tsInterfaceRegex.FindStringSubmatch(trimmed); len(m) > 1 {
			name := m[1]
			fileIndex.Symbols = append(fileIndex.Symbols, Symbol{
				ID:         fmt.Sprintf("%s:%s", filePath, name),
				Name:       name,
				Kind:       SymbolInterface,
				FilePath:   filePath,
				StartLine:  lineNum,
				EndLine:    lineNum,
				Signature:  trimmed,
				Docstring:  doc,
				IsExported: isExported,
			})
			recentComments = nil
			continue
		}

		// 4. Type alias
		if m := tsTypeRegex.FindStringSubmatch(trimmed); len(m) > 1 {
			name := m[1]
			fileIndex.Symbols = append(fileIndex.Symbols, Symbol{
				ID:         fmt.Sprintf("%s:%s", filePath, name),
				Name:       name,
				Kind:       SymbolType,
				FilePath:   filePath,
				StartLine:  lineNum,
				EndLine:    lineNum,
				Signature:  trimmed,
				Docstring:  doc,
				IsExported: isExported,
			})
			recentComments = nil
			continue
		}

		// 5. Function
		if m := tsFunctionRegex.FindStringSubmatch(trimmed); len(m) > 1 {
			name := m[1]
			fileIndex.Symbols = append(fileIndex.Symbols, Symbol{
				ID:         fmt.Sprintf("%s:%s", filePath, name),
				Name:       name,
				Kind:       SymbolFunction,
				FilePath:   filePath,
				StartLine:  lineNum,
				EndLine:    lineNum,
				Signature:  trimmed,
				Docstring:  doc,
				IsExported: isExported,
			})
			recentComments = nil
			continue
		}

		// 6. Arrow Function
		if m := tsArrowFuncRegex.FindStringSubmatch(trimmed); len(m) > 1 {
			name := m[1]
			fileIndex.Symbols = append(fileIndex.Symbols, Symbol{
				ID:         fmt.Sprintf("%s:%s", filePath, name),
				Name:       name,
				Kind:       SymbolFunction,
				FilePath:   filePath,
				StartLine:  lineNum,
				EndLine:    lineNum,
				Signature:  trimmed,
				Docstring:  doc,
				IsExported: isExported,
			})
			recentComments = nil
			continue
		}

		// 7. Method inside class
		if currentClass != "" && strings.HasPrefix(rawLine, "  ") || strings.HasPrefix(rawLine, "\t") {
			if m := tsMethodRegex.FindStringSubmatch(rawLine); len(m) > 1 {
				name := m[1]
				if name != "if" && name != "for" && name != "switch" && name != "while" {
					fileIndex.Symbols = append(fileIndex.Symbols, Symbol{
						ID:         fmt.Sprintf("%s:%s.%s", filePath, currentClass, name),
						Name:       name,
						Kind:       SymbolMethod,
						FilePath:   filePath,
						Container:  currentClass,
						StartLine:  lineNum,
						EndLine:    lineNum,
						Signature:  trimmed,
						Docstring:  doc,
						IsExported: true,
					})
					recentComments = nil
					continue
				}
			}
		}

		if trimmed == "}" {
			currentClass = ""
		}

		recentComments = nil
	}

	return fileIndex, nil
}

// ---------------------------------------------------------------------------
// Python Parser
// ---------------------------------------------------------------------------

type pythonParser struct{}

func (p *pythonParser) CanParse(filePath string) bool {
	return strings.ToLower(filepath.Ext(filePath)) == ".py"
}

var (
	pyImportRegex = regexp.MustCompile(`^(?:from\s+([a-zA-Z0-9_.]+)\s+import|import\s+([a-zA-Z0-9_.]+))`)
	pyClassRegex  = regexp.MustCompile(`^class\s+([a-zA-Z0-9_]+)(?:\(([^)]*)\))?:`)
	pyDefRegex    = regexp.MustCompile(`^def\s+([a-zA-Z0-9_]+)\s*\(([^)]*)\)(?:\s*->\s*[^:]+)?\s*:`)
)

func (p *pythonParser) Parse(filePath string, content []byte) (*FileIndex, error) {
	fileIndex := &FileIndex{
		FilePath: filePath,
		Language: "Python",
		ParsedAt: time.Now(),
	}

	scanner := bufio.NewScanner(bytes.NewReader(content))
	lineNum := 0
	var recentComments []string
	var currentClass string
	currentClassIndent := 0

	for scanner.Scan() {
		lineNum++
		rawLine := scanner.Text()
		trimmed := strings.TrimSpace(rawLine)

		if trimmed == "" {
			recentComments = nil
			continue
		}

		if strings.HasPrefix(trimmed, "#") {
			comment := strings.TrimSpace(strings.TrimPrefix(trimmed, "#"))
			recentComments = append(recentComments, comment)
			continue
		}

		indent := len(rawLine) - len(strings.TrimLeft(rawLine, " \t"))
		if currentClass != "" && indent <= currentClassIndent && trimmed != "" {
			currentClass = ""
		}

		doc := strings.Join(recentComments, "\n")

		// 1. Imports
		if m := pyImportRegex.FindStringSubmatch(trimmed); len(m) > 1 {
			imp := m[1]
			if imp == "" && len(m) > 2 {
				imp = m[2]
			}
			if imp != "" {
				fileIndex.Imports = append(fileIndex.Imports, imp)
			}
			recentComments = nil
			continue
		}

		// 2. Class
		if m := pyClassRegex.FindStringSubmatch(trimmed); len(m) > 1 {
			name := m[1]
			currentClass = name
			currentClassIndent = indent

			fileIndex.Symbols = append(fileIndex.Symbols, Symbol{
				ID:         fmt.Sprintf("%s:%s", filePath, name),
				Name:       name,
				Kind:       SymbolClass,
				FilePath:   filePath,
				StartLine:  lineNum,
				EndLine:    lineNum,
				Signature:  trimmed,
				Docstring:  doc,
				IsExported: !strings.HasPrefix(name, "_"),
			})
			recentComments = nil
			continue
		}

		// 3. Function or Method
		if m := pyDefRegex.FindStringSubmatch(trimmed); len(m) > 1 {
			name := m[1]
			kind := SymbolFunction
			container := ""

			if currentClass != "" && indent > currentClassIndent {
				kind = SymbolMethod
				container = currentClass
			}

			id := fmt.Sprintf("%s:%s", filePath, name)
			if container != "" {
				id = fmt.Sprintf("%s:%s.%s", filePath, container, name)
			}

			fileIndex.Symbols = append(fileIndex.Symbols, Symbol{
				ID:         id,
				Name:       name,
				Kind:       kind,
				FilePath:   filePath,
				Container:  container,
				StartLine:  lineNum,
				EndLine:    lineNum,
				Signature:  trimmed,
				Docstring:  doc,
				IsExported: !strings.HasPrefix(name, "_"),
			})
			recentComments = nil
			continue
		}

		recentComments = nil
	}

	return fileIndex, nil
}

func detectLanguageFromExt(filePath string) string {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".go":
		return "Go"
	case ".ts", ".tsx":
		return "TypeScript"
	case ".js", ".jsx", ".mjs", ".cjs":
		return "JavaScript"
	case ".py":
		return "Python"
	case ".rs":
		return "Rust"
	case ".java":
		return "Java"
	case ".kt", ".kts":
		return "Kotlin"
	case ".rb":
		return "Ruby"
	case ".php":
		return "PHP"
	case ".cs":
		return "C#"
	case ".c", ".h":
		return "C"
	case ".cpp", ".cc", ".cxx", ".hpp":
		return "C++"
	case ".dart":
		return "Dart"
	default:
		return ""
	}
}
