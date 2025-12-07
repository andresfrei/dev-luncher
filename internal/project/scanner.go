package project

import (
	"os"
	"path/filepath"
	"sort"
)

// ScanResult representa el resultado del escaneo
type ScanResult struct {
	Name    string
	Path    string
	Type    ProjectType
	IsValid bool
}

// Scan escanea la carpeta raíz y retorna todas las subcarpetas
func Scan(rootPath string) ([]ScanResult, error) {
	entries, err := os.ReadDir(rootPath)
	if err != nil {
		return nil, err
	}

	var results []ScanResult

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		name := entry.Name()

		// Ignorar carpetas ocultas y comunes no deseadas
		if shouldIgnore(name) {
			continue
		}

		fullPath := filepath.Join(rootPath, name)

		// Detectar tipo de proyecto
		detected := Detect(fullPath)

		results = append(results, ScanResult{
			Name:    name,
			Path:    fullPath,
			Type:    detected.Type,
			IsValid: isValidProject(fullPath),
		})
	}

	// Ordenar por nombre
	sort.Slice(results, func(i, j int) bool {
		return results[i].Name < results[j].Name
	})

	return results, nil
}

// shouldIgnore determina si una carpeta debe ser ignorada
func shouldIgnore(name string) bool {
	ignored := map[string]bool{
		".git":         true,
		".github":      true,
		".vscode":      true,
		".idea":        true,
		"node_modules": true,
		"vendor":       true,
		"dist":         true,
		"build":        true,
		"target":       true,
		"__pycache__":  true,
		".cache":       true,
		".npm":         true,
		".yarn":        true,
		"coverage":     true,
	}

	// Ignorar carpetas que empiezan con punto
	if len(name) > 0 && name[0] == '.' {
		return true
	}

	return ignored[name]
}

// isValidProject verifica si la carpeta parece ser un proyecto válido
func isValidProject(path string) bool {
	// Verificar que contiene al menos un archivo de proyecto conocido
	projectFiles := []string{
		"package.json",
		"requirements.txt",
		"pyproject.toml",
		"go.mod",
		"Cargo.toml",
		"docker-compose.yml",
		"docker-compose.yaml",
		"Dockerfile",
		"Makefile",
		".git",
		"README.md",
		"readme.md",
	}

	for _, file := range projectFiles {
		if hasFile(path, file) {
			return true
		}
	}

	// También verificar extensiones de proyecto
	extensions := []string{".csproj", ".sln", ".fsproj"}
	for _, ext := range extensions {
		if hasFileWithExt(path, ext) {
			return true
		}
	}

	return false
}

// GetProjectTypeIcon retorna un icono para el tipo de proyecto
func GetProjectTypeIcon(t ProjectType) string {
	icons := map[ProjectType]string{
		TypeNodeJS:  "📦",
		TypePython:  "🐍",
		TypeDotNet:  "🔷",
		TypeGo:      "🐹",
		TypeRust:    "🦀",
		TypeDocker:  "🐳",
		TypeGeneric: "📁",
	}

	if icon, ok := icons[t]; ok {
		return icon
	}
	return "📁"
}

// GetProjectTypeName retorna el nombre del tipo de proyecto
func GetProjectTypeName(t ProjectType) string {
	names := map[ProjectType]string{
		TypeNodeJS:  "Node.js",
		TypePython:  "Python",
		TypeDotNet:  ".NET",
		TypeGo:      "Go",
		TypeRust:    "Rust",
		TypeDocker:  "Docker",
		TypeGeneric: "Generic",
	}

	if name, ok := names[t]; ok {
		return name
	}
	return "Generic"
}
