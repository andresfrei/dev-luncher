package project

import (
	"os"
	"path/filepath"
	"testing"
)

// ═══════════════════════════════════════════════════════════════════════════
// detector.go tests
// ═══════════════════════════════════════════════════════════════════════════

func TestDetect_NodeJS(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{}`), 0644)

	result := Detect(dir)
	if result.Type != TypeNodeJS {
		t.Errorf("expected TypeNodeJS, got %s", result.Type)
	}
}

func TestDetect_Go(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example\n"), 0644)

	result := Detect(dir)
	if result.Type != TypeGo {
		t.Errorf("expected TypeGo, got %s", result.Type)
	}
}

func TestDetect_Python(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "requirements.txt"), []byte("flask\n"), 0644)

	result := Detect(dir)
	if result.Type != TypePython {
		t.Errorf("expected TypePython, got %s", result.Type)
	}
}

func TestDetect_Rust(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "Cargo.toml"), []byte("[package]\nname = \"app\"\n"), 0644)

	result := Detect(dir)
	if result.Type != TypeRust {
		t.Errorf("expected TypeRust, got %s", result.Type)
	}
}

func TestDetect_DotNet(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "MyApp.csproj"), []byte("<Project></Project>"), 0644)

	result := Detect(dir)
	if result.Type != TypeDotNet {
		t.Errorf("expected TypeDotNet, got %s", result.Type)
	}
}

func TestDetect_Docker(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "docker-compose.yml"), []byte("version: '3'\n"), 0644)

	result := Detect(dir)
	if result.Type != TypeDocker {
		t.Errorf("expected TypeDocker, got %s", result.Type)
	}
}

func TestDetect_EmptyDir(t *testing.T) {
	dir := t.TempDir()

	result := Detect(dir)
	if result.Type != TypeGeneric {
		t.Errorf("expected TypeGeneric, got %s", result.Type)
	}
}

func TestDetect_NodePackageManager_Pnpm(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{}`), 0644)
	os.WriteFile(filepath.Join(dir, "pnpm-lock.yaml"), []byte(""), 0644)

	result := Detect(dir)
	if result.PackageManager != "pnpm" {
		t.Errorf("expected pnpm, got %s", result.PackageManager)
	}
}

func TestDetect_NodePackageManager_Yarn(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{}`), 0644)
	os.WriteFile(filepath.Join(dir, "yarn.lock"), []byte(""), 0644)

	result := Detect(dir)
	if result.PackageManager != "yarn" {
		t.Errorf("expected yarn, got %s", result.PackageManager)
	}
}

func TestDetect_NodePackageManager_Bun(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{}`), 0644)
	os.WriteFile(filepath.Join(dir, "bun.lockb"), []byte(""), 0644)

	result := Detect(dir)
	if result.PackageManager != "bun" {
		t.Errorf("expected bun, got %s", result.PackageManager)
	}
}

func TestDetect_NodePackageManager_DefaultNpm(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{}`), 0644)

	result := Detect(dir)
	if result.PackageManager != "npm" {
		t.Errorf("expected npm, got %s", result.PackageManager)
	}
}

func TestDetect_NodeFramework_Next(t *testing.T) {
	dir := t.TempDir()
	pkg := `{"dependencies": {"next": "14.0.0"}}`
	os.WriteFile(filepath.Join(dir, "package.json"), []byte(pkg), 0644)

	result := Detect(dir)
	if result.Framework != "next" {
		t.Errorf("expected framework 'next', got %q", result.Framework)
	}
}

func TestDetect_NodeScripts(t *testing.T) {
	dir := t.TempDir()
	pkg := `{"scripts": {"dev": "next dev", "build": "next build"}}`
	os.WriteFile(filepath.Join(dir, "package.json"), []byte(pkg), 0644)

	result := Detect(dir)
	if len(result.Scripts) != 2 {
		t.Fatalf("expected 2 scripts, got %d", len(result.Scripts))
	}

	scriptMap := make(map[string]string)
	for _, s := range result.Scripts {
		scriptMap[s.Name] = s.Command
	}

	if scriptMap["dev"] != "next dev" {
		t.Errorf("expected script dev='next dev', got %q", scriptMap["dev"])
	}
	if scriptMap["build"] != "next build" {
		t.Errorf("expected script build='next build', got %q", scriptMap["build"])
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// scanner.go tests
// ═══════════════════════════════════════════════════════════════════════════

func TestScan_DetectsSubdirectories(t *testing.T) {
	root := t.TempDir()

	// Go project
	goDir := filepath.Join(root, "my-go-app")
	os.Mkdir(goDir, 0755)
	os.WriteFile(filepath.Join(goDir, "go.mod"), []byte("module example\n"), 0644)

	// Node project
	nodeDir := filepath.Join(root, "my-node-app")
	os.Mkdir(nodeDir, 0755)
	os.WriteFile(filepath.Join(nodeDir, "package.json"), []byte(`{}`), 0644)

	// Empty subdir
	emptyDir := filepath.Join(root, "empty")
	os.Mkdir(emptyDir, 0755)

	results, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}

	// Results are sorted by name: empty, my-go-app, my-node-app
	byName := make(map[string]ScanResult)
	for _, r := range results {
		byName[r.Name] = r
	}

	if byName["my-go-app"].Type != TypeGo {
		t.Errorf("expected my-go-app to be TypeGo, got %s", byName["my-go-app"].Type)
	}
	if byName["my-node-app"].Type != TypeNodeJS {
		t.Errorf("expected my-node-app to be TypeNodeJS, got %s", byName["my-node-app"].Type)
	}
	if byName["empty"].Type != TypeGeneric {
		t.Errorf("expected empty to be TypeGeneric, got %s", byName["empty"].Type)
	}
}

func TestScan_IgnoresHiddenDirs(t *testing.T) {
	root := t.TempDir()

	// Hidden directory
	hiddenDir := filepath.Join(root, ".hidden-project")
	os.Mkdir(hiddenDir, 0755)
	os.WriteFile(filepath.Join(hiddenDir, "go.mod"), []byte("module example\n"), 0644)

	// Visible directory
	visibleDir := filepath.Join(root, "visible")
	os.Mkdir(visibleDir, 0755)

	results, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("expected 1 result (hidden should be ignored), got %d", len(results))
	}
	if results[0].Name != "visible" {
		t.Errorf("expected 'visible', got %q", results[0].Name)
	}
}

func TestScan_IgnoresNodeModules(t *testing.T) {
	root := t.TempDir()

	// node_modules directory
	nmDir := filepath.Join(root, "node_modules")
	os.Mkdir(nmDir, 0755)
	os.WriteFile(filepath.Join(nmDir, "package.json"), []byte(`{}`), 0644)

	// Real project
	projDir := filepath.Join(root, "app")
	os.Mkdir(projDir, 0755)

	results, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("expected 1 result (node_modules should be ignored), got %d", len(results))
	}
	if results[0].Name != "app" {
		t.Errorf("expected 'app', got %q", results[0].Name)
	}
}

func TestGetProjectTypeIcon(t *testing.T) {
	tests := []struct {
		ptype ProjectType
		want  string
	}{
		{TypeNodeJS, "📦"},
		{TypeGo, "🐹"},
		{TypePython, "🐍"},
		{TypeRust, "🦀"},
		{TypeDocker, "🐳"},
		{TypeDotNet, "🔷"},
		{TypeGeneric, "📁"},
		{ProjectType("unknown"), "📁"},
	}

	for _, tt := range tests {
		got := GetProjectTypeIcon(tt.ptype)
		if got != tt.want {
			t.Errorf("GetProjectTypeIcon(%q) = %q, want %q", tt.ptype, got, tt.want)
		}
	}
}

func TestGetProjectTypeName(t *testing.T) {
	tests := []struct {
		ptype ProjectType
		want  string
	}{
		{TypeNodeJS, "Node.js"},
		{TypeGo, "Go"},
		{TypePython, "Python"},
		{TypeRust, "Rust"},
		{TypeDocker, "Docker"},
		{TypeDotNet, ".NET"},
		{TypeGeneric, "Generic"},
		{ProjectType("unknown"), "Generic"},
	}

	for _, tt := range tests {
		got := GetProjectTypeName(tt.ptype)
		if got != tt.want {
			t.Errorf("GetProjectTypeName(%q) = %q, want %q", tt.ptype, got, tt.want)
		}
	}
}
