package project

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// ProjectType representa el tipo de proyecto detectado
type ProjectType string

const (
	TypeNodeJS  ProjectType = "nodejs"
	TypePython  ProjectType = "python"
	TypeDotNet  ProjectType = "dotnet"
	TypeGo      ProjectType = "go"
	TypeRust    ProjectType = "rust"
	TypeDocker  ProjectType = "docker"
	TypeGeneric ProjectType = "generic"
)

// DetectedProject contiene información del proyecto detectado
type DetectedProject struct {
	Type           ProjectType
	PackageManager string   // npm, pnpm, yarn, bun, pip, etc.
	Scripts        []Script // Scripts disponibles (de package.json, etc.)
	Framework      string   // next, react, django, fastapi, etc.
}

// Script representa un script disponible
type Script struct {
	Name    string
	Command string
}

// Detect detecta el tipo de proyecto analizando los archivos
func Detect(projectPath string) DetectedProject {
	result := DetectedProject{
		Type: TypeGeneric,
	}

	// Node.js - package.json
	if hasFile(projectPath, "package.json") {
		result.Type = TypeNodeJS
		result.PackageManager = detectNodePackageManager(projectPath)
		result.Scripts = readNodeScripts(projectPath)
		result.Framework = detectNodeFramework(projectPath)
		return result
	}

	// Python
	if hasFile(projectPath, "requirements.txt") ||
		hasFile(projectPath, "pyproject.toml") ||
		hasFile(projectPath, "setup.py") ||
		hasFile(projectPath, "Pipfile") {
		result.Type = TypePython
		result.PackageManager = detectPythonPackageManager(projectPath)
		result.Framework = detectPythonFramework(projectPath)
		result.Scripts = getPythonScripts(result.Framework)
		return result
	}

	// .NET
	if hasFileWithExt(projectPath, ".csproj") || hasFileWithExt(projectPath, ".sln") {
		result.Type = TypeDotNet
		result.Scripts = getDotNetScripts()
		return result
	}

	// Go
	if hasFile(projectPath, "go.mod") {
		result.Type = TypeGo
		result.Scripts = getGoScripts()
		return result
	}

	// Rust
	if hasFile(projectPath, "Cargo.toml") {
		result.Type = TypeRust
		result.Scripts = getRustScripts()
		return result
	}

	// Docker
	if hasFile(projectPath, "docker-compose.yml") ||
		hasFile(projectPath, "docker-compose.yaml") ||
		hasFile(projectPath, "Dockerfile") {
		result.Type = TypeDocker
		result.Scripts = getDockerScripts(projectPath)
		return result
	}

	return result
}

// hasFile verifica si existe un archivo en la ruta
func hasFile(projectPath, filename string) bool {
	_, err := os.Stat(filepath.Join(projectPath, filename))
	return err == nil
}

// hasFileWithExt verifica si existe algún archivo con la extensión dada
func hasFileWithExt(projectPath, ext string) bool {
	entries, err := os.ReadDir(projectPath)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ext {
			return true
		}
	}
	return false
}

// ═══════════════════════════════════════════════════════════════════════════
// NODE.JS
// ═══════════════════════════════════════════════════════════════════════════

func detectNodePackageManager(projectPath string) string {
	if hasFile(projectPath, "pnpm-lock.yaml") {
		return "pnpm"
	}
	if hasFile(projectPath, "yarn.lock") {
		return "yarn"
	}
	if hasFile(projectPath, "bun.lockb") {
		return "bun"
	}
	return "npm"
}

func readNodeScripts(projectPath string) []Script {
	pkgPath := filepath.Join(projectPath, "package.json")
	data, err := os.ReadFile(pkgPath)
	if err != nil {
		return nil
	}

	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil
	}

	var scripts []Script
	for name, cmd := range pkg.Scripts {
		scripts = append(scripts, Script{Name: name, Command: cmd})
	}
	return scripts
}

func detectNodeFramework(projectPath string) string {
	pkgPath := filepath.Join(projectPath, "package.json")
	data, err := os.ReadFile(pkgPath)
	if err != nil {
		return ""
	}

	var pkg struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return ""
	}

	// Combinar dependencias
	deps := make(map[string]bool)
	for k := range pkg.Dependencies {
		deps[k] = true
	}
	for k := range pkg.DevDependencies {
		deps[k] = true
	}

	// Detectar framework
	if deps["next"] {
		return "next"
	}
	if deps["nuxt"] {
		return "nuxt"
	}
	if deps["@angular/core"] {
		return "angular"
	}
	if deps["vue"] {
		return "vue"
	}
	if deps["react"] {
		return "react"
	}
	if deps["svelte"] {
		return "svelte"
	}
	if deps["express"] {
		return "express"
	}
	if deps["fastify"] {
		return "fastify"
	}
	if deps["nestjs"] || deps["@nestjs/core"] {
		return "nestjs"
	}

	return ""
}

// ═══════════════════════════════════════════════════════════════════════════
// PYTHON
// ═══════════════════════════════════════════════════════════════════════════

func detectPythonPackageManager(projectPath string) string {
	if hasFile(projectPath, "Pipfile") {
		return "pipenv"
	}
	if hasFile(projectPath, "poetry.lock") || hasFile(projectPath, "pyproject.toml") {
		// Verificar si es poetry
		data, err := os.ReadFile(filepath.Join(projectPath, "pyproject.toml"))
		if err == nil && contains(string(data), "[tool.poetry]") {
			return "poetry"
		}
	}
	if hasFile(projectPath, "uv.lock") {
		return "uv"
	}
	return "pip"
}

func detectPythonFramework(projectPath string) string {
	if hasFile(projectPath, "manage.py") {
		return "django"
	}

	// Buscar en requirements.txt
	reqPath := filepath.Join(projectPath, "requirements.txt")
	if data, err := os.ReadFile(reqPath); err == nil {
		content := string(data)
		if contains(content, "fastapi") {
			return "fastapi"
		}
		if contains(content, "flask") {
			return "flask"
		}
		if contains(content, "django") {
			return "django"
		}
	}

	// Buscar archivos comunes
	if hasFile(projectPath, "app.py") || hasFile(projectPath, "main.py") {
		// Leer contenido para detectar
		for _, filename := range []string{"app.py", "main.py"} {
			if data, err := os.ReadFile(filepath.Join(projectPath, filename)); err == nil {
				content := string(data)
				if contains(content, "FastAPI") {
					return "fastapi"
				}
				if contains(content, "Flask") {
					return "flask"
				}
			}
		}
	}

	return ""
}

func getPythonScripts(framework string) []Script {
	scripts := []Script{}

	switch framework {
	case "django":
		scripts = append(scripts,
			Script{Name: "runserver", Command: "python manage.py runserver"},
			Script{Name: "migrate", Command: "python manage.py migrate"},
			Script{Name: "shell", Command: "python manage.py shell"},
		)
	case "fastapi":
		scripts = append(scripts,
			Script{Name: "dev", Command: "uvicorn main:app --reload"},
			Script{Name: "start", Command: "uvicorn main:app"},
		)
	case "flask":
		scripts = append(scripts,
			Script{Name: "dev", Command: "flask run --debug"},
			Script{Name: "start", Command: "flask run"},
		)
	default:
		scripts = append(scripts,
			Script{Name: "main", Command: "python main.py"},
			Script{Name: "app", Command: "python app.py"},
		)
	}

	return scripts
}

// ═══════════════════════════════════════════════════════════════════════════
// .NET
// ═══════════════════════════════════════════════════════════════════════════

func getDotNetScripts() []Script {
	return []Script{
		{Name: "run", Command: "dotnet run"},
		{Name: "watch", Command: "dotnet watch run"},
		{Name: "build", Command: "dotnet build"},
		{Name: "test", Command: "dotnet test"},
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// GO
// ═══════════════════════════════════════════════════════════════════════════

func getGoScripts() []Script {
	return []Script{
		{Name: "run", Command: "go run ."},
		{Name: "build", Command: "go build"},
		{Name: "test", Command: "go test ./..."},
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// RUST
// ═══════════════════════════════════════════════════════════════════════════

func getRustScripts() []Script {
	return []Script{
		{Name: "run", Command: "cargo run"},
		{Name: "build", Command: "cargo build"},
		{Name: "test", Command: "cargo test"},
		{Name: "release", Command: "cargo build --release"},
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// DOCKER
// ═══════════════════════════════════════════════════════════════════════════

func getDockerScripts(projectPath string) []Script {
	scripts := []Script{}

	if hasFile(projectPath, "docker-compose.yml") || hasFile(projectPath, "docker-compose.yaml") {
		scripts = append(scripts,
			Script{Name: "up", Command: "docker-compose up"},
			Script{Name: "up-d", Command: "docker-compose up -d"},
			Script{Name: "down", Command: "docker-compose down"},
			Script{Name: "logs", Command: "docker-compose logs -f"},
		)
	} else if hasFile(projectPath, "Dockerfile") {
		scripts = append(scripts,
			Script{Name: "build", Command: "docker build -t app ."},
			Script{Name: "run", Command: "docker run -it app"},
		)
	}

	return scripts
}

// ═══════════════════════════════════════════════════════════════════════════
// HELPERS
// ═══════════════════════════════════════════════════════════════════════════

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsImpl(s, substr))
}

func containsImpl(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
