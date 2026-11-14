package project

import (
	"bufio"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// DetectTechnologies analyzes the files in a project to discover
// programming languages, frameworks, package managers, build tools,
// dependencies, and configuration files.
func DetectTechnologies(root string, files []ProjectFile) DetectionResult {
	d := newDetector(root, files)
	return d.detect()
}

type detector struct {
	root     string
	files    []ProjectFile
	fileMap  map[string]ProjectFile
	baseMap  map[string][]string // basename -> relative paths
	extMap   map[string]int      // extension -> count

	languages       map[string]bool
	frameworks      map[string]bool
	buildTools      map[string]bool
	packageManagers map[string]bool
	dependencies    map[string]bool
	configFiles     map[string]bool
}

func newDetector(root string, files []ProjectFile) *detector {
	d := &detector{
		root:            root,
		files:           files,
		fileMap:         make(map[string]ProjectFile, len(files)),
		baseMap:         make(map[string][]string),
		extMap:          make(map[string]int),
		languages:       make(map[string]bool),
		frameworks:      make(map[string]bool),
		buildTools:      make(map[string]bool),
		packageManagers: make(map[string]bool),
		dependencies:    make(map[string]bool),
		configFiles:     make(map[string]bool),
	}

	for _, f := range files {
		d.fileMap[f.Path] = f
		base := path.Base(f.Path)
		d.baseMap[base] = append(d.baseMap[base], f.Path)
		ext := strings.ToLower(f.Extension)
		if ext != "" {
			d.extMap[ext]++
		}
	}

	return d
}

func (d *detector) detect() DetectionResult {
	// 1. Inspect manifests and configurations
	d.inspectGo()
	d.inspectNode()
	d.inspectPython()
	d.inspectRust()
	d.inspectJavaAndKotlin()
	d.inspectDart()
	d.inspectCppAndC()
	d.inspectWails()

	// 2. Identify important configuration files
	d.detectConfigFiles()

	// 3. Fallback: detect programming languages by file extensions
	d.detectLanguagesFromExtensions()

	return DetectionResult{
		Languages:       sortMapKeys(d.languages),
		Frameworks:      sortMapKeys(d.frameworks),
		BuildTools:      sortMapKeys(d.buildTools),
		PackageManagers: sortMapKeys(d.packageManagers),
		Dependencies:    sortMapKeys(d.dependencies),
		ConfigFiles:     sortMapKeys(d.configFiles),
	}
}

// ---------------------------------------------------------------------------
// Go inspection
// ---------------------------------------------------------------------------

func (d *detector) inspectGo() {
	paths, ok := d.baseMap["go.mod"]
	if !ok {
		return
	}

	d.languages["Go"] = true
	d.packageManagers["Go Modules"] = true
	d.buildTools["go"] = true

	for _, relPath := range paths {
		content, err := d.readFile(relPath)
		if err != nil {
			continue
		}
		d.parseGoMod(content)
	}
}

func (d *detector) parseGoMod(content string) {
	scanner := bufio.NewScanner(strings.NewReader(content))
	inRequireBlock := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}

		if line == "require (" {
			inRequireBlock = true
			continue
		}
		if inRequireBlock && line == ")" {
			inRequireBlock = false
			continue
		}

		if inRequireBlock || strings.HasPrefix(line, "require ") {
			reqLine := line
			if strings.HasPrefix(reqLine, "require ") {
				reqLine = strings.TrimPrefix(reqLine, "require ")
			}

			// Ignore indirect dependencies
			if strings.Contains(reqLine, "// indirect") {
				continue
			}

			parts := strings.Fields(reqLine)
			if len(parts) >= 1 {
				dep := parts[0]
				d.dependencies[dep] = true

				// Check for known Go frameworks and libraries
				switch {
				case strings.Contains(dep, "github.com/wailsapp/wails"):
					d.frameworks["Wails"] = true
				case strings.Contains(dep, "github.com/gin-gonic/gin"):
					d.frameworks["Gin"] = true
				case strings.Contains(dep, "github.com/labstack/echo"):
					d.frameworks["Echo"] = true
				case strings.Contains(dep, "github.com/gofiber/fiber"):
					d.frameworks["Fiber"] = true
				case strings.Contains(dep, "github.com/gorilla/mux"):
					d.frameworks["Gorilla Mux"] = true
				case strings.Contains(dep, "google.golang.org/grpc"):
					d.frameworks["gRPC"] = true
				case strings.Contains(dep, "github.com/spf13/cobra"):
					d.frameworks["Cobra"] = true
				case strings.Contains(dep, "github.com/spf13/viper"):
					d.frameworks["Viper"] = true
				}
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Node / JavaScript / TypeScript inspection
// ---------------------------------------------------------------------------

type packageJSON struct {
	Name            string            `json:"name"`
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
	PackageManager  string            `json:"packageManager"`
}

func (d *detector) inspectNode() {
	paths, ok := d.baseMap["package.json"]
	if !ok {
		return
	}

	d.languages["JavaScript"] = true

	// Check if TypeScript is in use
	hasTSConfig := len(d.baseMap["tsconfig.json"]) > 0
	hasTSExt := d.extMap[".ts"] > 0 || d.extMap[".tsx"] > 0

	for _, relPath := range paths {
		content, err := d.readFile(relPath)
		if err != nil {
			continue
		}

		var pkg packageJSON
		if err := json.Unmarshal([]byte(content), &pkg); err != nil {
			continue
		}

		// Check packageManager field
		if pkg.PackageManager != "" {
			pm := strings.Split(pkg.PackageManager, "@")[0]
			if pm != "" {
				d.packageManagers[pm] = true
			}
		}

		checkDep := func(name string) {
			d.dependencies[name] = true

			// Check frameworks
			switch name {
			case "react", "react-dom":
				d.frameworks["React"] = true
			case "vue":
				d.frameworks["Vue"] = true
			case "@angular/core":
				d.frameworks["Angular"] = true
			case "next":
				d.frameworks["Next.js"] = true
			case "nuxt":
				d.frameworks["Nuxt"] = true
			case "svelte", "@sveltejs/kit":
				d.frameworks["Svelte"] = true
			case "express":
				d.frameworks["Express"] = true
			case "fastify":
				d.frameworks["Fastify"] = true
			case "@nestjs/core":
				d.frameworks["NestJS"] = true
			case "tailwindcss":
				d.frameworks["Tailwind CSS"] = true
			case "electron":
				d.frameworks["Electron"] = true
			case "typescript":
				d.languages["TypeScript"] = true
			}

			// Check build tools
			switch name {
			case "vite":
				d.buildTools["Vite"] = true
			case "webpack":
				d.buildTools["Webpack"] = true
			case "esbuild":
				d.buildTools["esbuild"] = true
			case "rollup":
				d.buildTools["Rollup"] = true
			case "turbo":
				d.buildTools["Turborepo"] = true
			case "gulp":
				d.buildTools["Gulp"] = true
			case "tsup":
				d.buildTools["tsup"] = true
			}
		}

		for dep := range pkg.Dependencies {
			checkDep(dep)
		}
		for dep := range pkg.DevDependencies {
			checkDep(dep)
		}
	}

	if hasTSConfig || hasTSExt {
		d.languages["TypeScript"] = true
	}

	// Detect package manager by lockfiles if not explicitly declared
	if len(d.packageManagers) == 0 {
		if len(d.baseMap["pnpm-lock.yaml"]) > 0 {
			d.packageManagers["pnpm"] = true
		} else if len(d.baseMap["yarn.lock"]) > 0 {
			d.packageManagers["yarn"] = true
		} else if len(d.baseMap["bun.lockb"]) > 0 || len(d.baseMap["bun.lock"]) > 0 {
			d.packageManagers["bun"] = true
		} else if len(d.baseMap["package-lock.json"]) > 0 {
			d.packageManagers["npm"] = true
		} else {
			d.packageManagers["npm"] = true
		}
	}
}

// ---------------------------------------------------------------------------
// Python inspection
// ---------------------------------------------------------------------------

func (d *detector) inspectPython() {
	hasReqs := len(d.baseMap["requirements.txt"]) > 0
	hasPyProject := len(d.baseMap["pyproject.toml"]) > 0
	hasPipfile := len(d.baseMap["Pipfile"]) > 0
	hasSetupPy := len(d.baseMap["setup.py"]) > 0

	if !hasReqs && !hasPyProject && !hasPipfile && !hasSetupPy {
		return
	}

	d.languages["Python"] = true

	if hasPipfile {
		d.packageManagers["Pipenv"] = true
	}

	// Parse requirements.txt
	for _, relPath := range d.baseMap["requirements.txt"] {
		d.packageManagers["pip"] = true
		content, err := d.readFile(relPath)
		if err != nil {
			continue
		}
		d.parseRequirementsTxt(content)
	}

	// Parse pyproject.toml
	for _, relPath := range d.baseMap["pyproject.toml"] {
		content, err := d.readFile(relPath)
		if err != nil {
			continue
		}
		d.parsePyprojectToml(content)
	}
}

func (d *detector) parseRequirementsTxt(content string) {
	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "-") {
			continue
		}

		// Strip trailing inline comments
		if idx := strings.Index(line, "#"); idx != -1 {
			line = strings.TrimSpace(line[:idx])
		}

		// Split on version specifiers: ==, >=, <=, ~=, !=, <, >, ;
		parts := strings.FieldsFunc(line, func(r rune) bool {
			return r == '=' || r == '>' || r == '<' || r == '~' || r == '!' || r == ';' || r == ' ' || r == '['
		})
		if len(parts) > 0 {
			pkg := strings.TrimSpace(parts[0])
			if pkg != "" {
				d.dependencies[pkg] = true
				d.checkPythonFramework(pkg)
			}
		}
	}
}

func (d *detector) parsePyprojectToml(content string) {
	if strings.Contains(content, "[tool.poetry") {
		d.packageManagers["Poetry"] = true
		d.buildTools["Poetry"] = true
	}
	if strings.Contains(content, "[tool.flit") {
		d.buildTools["Flit"] = true
	}
	if strings.Contains(content, "[tool.hatch") {
		d.buildTools["Hatch"] = true
	}
	if strings.Contains(content, "[tool.pdm") {
		d.packageManagers["PDM"] = true
	}

	scanner := bufio.NewScanner(strings.NewReader(content))
	inDependencies := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[") {
			if strings.Contains(line, "dependencies") {
				inDependencies = true
			} else {
				inDependencies = false
			}
			continue
		}

		if inDependencies && strings.Contains(line, "=") {
			parts := strings.SplitN(line, "=", 2)
			pkg := strings.Trim(strings.TrimSpace(parts[0]), `"'`)
			if pkg != "" && pkg != "python" {
				d.dependencies[pkg] = true
				d.checkPythonFramework(pkg)
			}
		}
	}
}

func (d *detector) checkPythonFramework(pkg string) {
	lower := strings.ToLower(pkg)
	switch lower {
	case "django":
		d.frameworks["Django"] = true
	case "flask":
		d.frameworks["Flask"] = true
	case "fastapi":
		d.frameworks["FastAPI"] = true
	case "torch", "pytorch":
		d.frameworks["PyTorch"] = true
	case "tensorflow":
		d.frameworks["TensorFlow"] = true
	case "celery":
		d.frameworks["Celery"] = true
	case "pandas":
		d.frameworks["Pandas"] = true
	case "numpy":
		d.frameworks["NumPy"] = true
	}
}

// ---------------------------------------------------------------------------
// Rust inspection
// ---------------------------------------------------------------------------

func (d *detector) inspectRust() {
	paths, ok := d.baseMap["Cargo.toml"]
	if !ok {
		return
	}

	d.languages["Rust"] = true
	d.packageManagers["Cargo"] = true
	d.buildTools["Cargo"] = true

	for _, relPath := range paths {
		content, err := d.readFile(relPath)
		if err != nil {
			continue
		}
		d.parseCargoToml(content)
	}
}

func (d *detector) parseCargoToml(content string) {
	scanner := bufio.NewScanner(strings.NewReader(content))
	inDeps := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[") {
			inDeps = strings.HasPrefix(line, "[dependencies") ||
				strings.HasPrefix(line, "[dev-dependencies")
			continue
		}

		if inDeps && strings.Contains(line, "=") {
			parts := strings.SplitN(line, "=", 2)
			crate := strings.Trim(strings.TrimSpace(parts[0]), `"'`)
			if crate != "" {
				d.dependencies[crate] = true

				switch crate {
				case "actix-web":
					d.frameworks["Actix Web"] = true
				case "axum":
					d.frameworks["Axum"] = true
				case "tokio":
					d.frameworks["Tokio"] = true
				case "tauri":
					d.frameworks["Tauri"] = true
				case "rocket":
					d.frameworks["Rocket"] = true
				}
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Java & Kotlin inspection
// ---------------------------------------------------------------------------

var xmlTagRegex = regexp.MustCompile(`<artifactId>([^<]+)</artifactId>`)

func (d *detector) inspectJavaAndKotlin() {
	hasPom := len(d.baseMap["pom.xml"]) > 0
	hasGradle := len(d.baseMap["build.gradle"]) > 0 || len(d.baseMap["build.gradle.kts"]) > 0

	if hasPom {
		d.languages["Java"] = true
		d.packageManagers["Maven"] = true
		d.buildTools["Maven"] = true

		for _, relPath := range d.baseMap["pom.xml"] {
			content, err := d.readFile(relPath)
			if err != nil {
				continue
			}
			if strings.Contains(content, "spring-boot") {
				d.frameworks["Spring Boot"] = true
			}
			if strings.Contains(content, "quarkus") {
				d.frameworks["Quarkus"] = true
			}
			if strings.Contains(content, "micronaut") {
				d.frameworks["Micronaut"] = true
			}

			matches := xmlTagRegex.FindAllStringSubmatch(content, -1)
			for _, m := range matches {
				if len(m) > 1 {
					d.dependencies[m[1]] = true
				}
			}
		}
	}

	if hasGradle {
		d.languages["Java"] = true
		d.packageManagers["Gradle"] = true
		d.buildTools["Gradle"] = true

		if len(d.baseMap["build.gradle.kts"]) > 0 || d.extMap[".kt"] > 0 {
			d.languages["Kotlin"] = true
		}

		checkGradle := func(relPath string) {
			content, err := d.readFile(relPath)
			if err != nil {
				return
			}
			if strings.Contains(content, "org.springframework.boot") || strings.Contains(content, "spring-boot") {
				d.frameworks["Spring Boot"] = true
			}
			if strings.Contains(content, "com.android") {
				d.frameworks["Android"] = true
			}
		}

		for _, p := range d.baseMap["build.gradle"] {
			checkGradle(p)
		}
		for _, p := range d.baseMap["build.gradle.kts"] {
			checkGradle(p)
		}
	}
}

// ---------------------------------------------------------------------------
// Dart & Flutter inspection
// ---------------------------------------------------------------------------

func (d *detector) inspectDart() {
	paths, ok := d.baseMap["pubspec.yaml"]
	if !ok {
		return
	}

	d.languages["Dart"] = true
	d.packageManagers["Pub"] = true

	for _, relPath := range paths {
		content, err := d.readFile(relPath)
		if err != nil {
			continue
		}

		if strings.Contains(content, "flutter:") || strings.Contains(content, "sdk: flutter") {
			d.frameworks["Flutter"] = true
		}

		scanner := bufio.NewScanner(strings.NewReader(content))
		inDeps := false
		for scanner.Scan() {
			line := scanner.Text()
			trimmed := strings.TrimSpace(line)

			if trimmed == "dependencies:" || trimmed == "dev_dependencies:" {
				inDeps = true
				continue
			}
			if inDeps && len(line) > 0 && line[0] != ' ' && line[0] != '\t' {
				inDeps = false
				continue
			}

			if inDeps && strings.Contains(trimmed, ":") {
				parts := strings.SplitN(trimmed, ":", 2)
				depName := strings.TrimSpace(parts[0])
				if depName != "" && depName != "flutter" && depName != "flutter_test" {
					d.dependencies[depName] = true
				}
			}
		}
	}
}

// ---------------------------------------------------------------------------
// C & C++ inspection
// ---------------------------------------------------------------------------

func (d *detector) inspectCppAndC() {
	if len(d.baseMap["CMakeLists.txt"]) > 0 {
		d.buildTools["CMake"] = true
	}
	if len(d.baseMap["Makefile"]) > 0 {
		d.buildTools["Make"] = true
	}

	hasC := d.extMap[".c"] > 0 || d.extMap[".h"] > 0
	hasCpp := d.extMap[".cpp"] > 0 || d.extMap[".cc"] > 0 || d.extMap[".cxx"] > 0 || d.extMap[".hpp"] > 0

	if hasC {
		d.languages["C"] = true
	}
	if hasCpp {
		d.languages["C++"] = true
	}
}

// ---------------------------------------------------------------------------
// Wails inspection
// ---------------------------------------------------------------------------

func (d *detector) inspectWails() {
	if len(d.baseMap["wails.json"]) > 0 {
		d.frameworks["Wails"] = true
		d.buildTools["Wails CLI"] = true
	}
}

// ---------------------------------------------------------------------------
// Important configuration files
// ---------------------------------------------------------------------------

func (d *detector) detectConfigFiles() {
	knownConfigs := map[string]bool{
		"wails.json":            true,
		"package.json":          true,
		"go.mod":                true,
		"Cargo.toml":            true,
		"pyproject.toml":        true,
		"requirements.txt":      true,
		"pom.xml":               true,
		"build.gradle":          true,
		"build.gradle.kts":      true,
		"pubspec.yaml":          true,
		"CMakeLists.txt":        true,
		"Makefile":              true,
		"Dockerfile":            true,
		"docker-compose.yml":    true,
		"docker-compose.yaml":   true,
		".env":                  true,
		".env.example":          true,
		".env.local":            true,
		"tsconfig.json":         true,
		"vite.config.ts":        true,
		"vite.config.js":        true,
		"webpack.config.js":     true,
		"rollup.config.js":      true,
	}

	for _, f := range d.files {
		base := path.Base(f.Path)

		if knownConfigs[base] {
			d.configFiles[f.Path] = true
			continue
		}

		// Pattern checks
		if strings.HasPrefix(base, "tsconfig.") && strings.HasSuffix(base, ".json") {
			d.configFiles[f.Path] = true
		} else if strings.HasPrefix(base, "vite.config.") {
			d.configFiles[f.Path] = true
		} else if strings.HasPrefix(base, ".env.") {
			d.configFiles[f.Path] = true
		} else if strings.HasPrefix(f.Path, ".github/workflows/") && (strings.HasSuffix(base, ".yml") || strings.HasSuffix(base, ".yaml")) {
			d.configFiles[f.Path] = true
		}
	}
}

// ---------------------------------------------------------------------------
// Fallback: detect programming languages from extensions
// ---------------------------------------------------------------------------

var extensionLanguageMap = map[string]string{
	".go":    "Go",
	".ts":    "TypeScript",
	".tsx":   "TypeScript",
	".js":    "JavaScript",
	".jsx":   "JavaScript",
	".mjs":   "JavaScript",
	".cjs":   "JavaScript",
	".py":    "Python",
	".rs":    "Rust",
	".java":  "Java",
	".kt":    "Kotlin",
	".kts":   "Kotlin",
	".rb":    "Ruby",
	".php":   "PHP",
	".cs":    "C#",
	".cpp":   "C++",
	".cc":    "C++",
	".cxx":   "C++",
	".hpp":   "C++",
	".c":     "C",
	".h":     "C",
	".dart":  "Dart",
	".swift": "Swift",
	".html":  "HTML",
	".css":   "CSS",
	".scss":  "CSS",
	".sql":   "SQL",
	".sh":    "Shell",
	".bash":  "Shell",
}

func (d *detector) detectLanguagesFromExtensions() {
	for ext, count := range d.extMap {
		if count > 0 {
			if lang, ok := extensionLanguageMap[ext]; ok {
				d.languages[lang] = true
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func (d *detector) readFile(relPath string) (string, error) {
	fullPath := filepath.Join(d.root, filepath.FromSlash(relPath))
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func sortMapKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
