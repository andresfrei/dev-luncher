package config

import (
	"os"
	"path/filepath"
	"testing"
)

// setupTestHome overrides HOME so GetConfigDir() resolves inside a temp dir.
// Returns the temp home path and a cleanup function that restores HOME.
func setupTestHome(t *testing.T) string {
	t.Helper()
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	return tmpHome
}

func TestLoad_CreatesDefaultWhenMissing(t *testing.T) {
	setupTestHome(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if cfg == nil {
		t.Fatal("Load() returned nil config")
	}

	if cfg.Version == "" {
		t.Error("expected Version to be set in default config")
	}

	if cfg.Projects == nil {
		t.Error("expected Projects map to be initialized")
	}

	// Verify the config file was created on disk
	if _, err := os.Stat(GetConfigPath()); os.IsNotExist(err) {
		t.Error("expected config file to be created on disk")
	}
}

func TestSave_Load_RoundTrip(t *testing.T) {
	setupTestHome(t)

	original := &Config{
		Version:  "v1.0.0-test",
		Language: "es",
		Root:     "/tmp/projects",
		Projects: map[string]ProjectConfig{
			"alpha": {Editor: "code", Commands: []string{"npm start"}},
			"beta":  {Editor: "cursor"},
		},
	}

	if err := original.Save(); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if loaded.Version != original.Version {
		t.Errorf("Version = %q, want %q", loaded.Version, original.Version)
	}
	if loaded.Language != original.Language {
		t.Errorf("Language = %q, want %q", loaded.Language, original.Language)
	}
	if loaded.Root != original.Root {
		t.Errorf("Root = %q, want %q", loaded.Root, original.Root)
	}
	if len(loaded.Projects) != len(original.Projects) {
		t.Fatalf("Projects count = %d, want %d", len(loaded.Projects), len(original.Projects))
	}

	alphaProj, ok := loaded.Projects["alpha"]
	if !ok {
		t.Fatal("project 'alpha' missing after round-trip")
	}
	if alphaProj.Editor != "code" {
		t.Errorf("alpha.Editor = %q, want %q", alphaProj.Editor, "code")
	}
	if len(alphaProj.Commands) != 1 || alphaProj.Commands[0] != "npm start" {
		t.Errorf("alpha.Commands = %v, want [npm start]", alphaProj.Commands)
	}
}

func TestSetRoot_ValidDir(t *testing.T) {
	setupTestHome(t)

	cfg := &Config{
		Version:  "v1.0.0",
		Projects: make(map[string]ProjectConfig),
	}
	if err := cfg.Save(); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	validDir := t.TempDir()
	if err := cfg.SetRoot(validDir); err != nil {
		t.Fatalf("SetRoot(%q) error: %v", validDir, err)
	}

	// SetRoot resolves to absolute path
	absDir, _ := filepath.Abs(validDir)
	if cfg.Root != absDir {
		t.Errorf("Root = %q, want %q", cfg.Root, absDir)
	}
}

func TestSetRoot_NonExistentDir(t *testing.T) {
	setupTestHome(t)

	cfg := &Config{
		Version:  "v1.0.0",
		Projects: make(map[string]ProjectConfig),
	}
	if err := cfg.Save(); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	err := cfg.SetRoot("/nonexistent/path/that/does/not/exist")
	if err == nil {
		t.Fatal("SetRoot() with non-existent path should return error")
	}
}

func TestAddProject(t *testing.T) {
	setupTestHome(t)

	cfg := &Config{
		Version:  "v1.0.0",
		Projects: make(map[string]ProjectConfig),
	}
	if err := cfg.Save(); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	// Add new project
	if err := cfg.AddProject("myproject"); err != nil {
		t.Fatalf("AddProject('myproject') error: %v", err)
	}

	if _, exists := cfg.Projects["myproject"]; !exists {
		t.Error("project 'myproject' not found after AddProject")
	}
}

func TestAddProject_Duplicate(t *testing.T) {
	setupTestHome(t)

	cfg := &Config{
		Version: "v1.0.0",
		Projects: map[string]ProjectConfig{
			"existing": {},
		},
	}
	if err := cfg.Save(); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	err := cfg.AddProject("existing")
	if err == nil {
		t.Fatal("AddProject() with duplicate should return error")
	}
	if err != os.ErrExist {
		t.Errorf("expected os.ErrExist, got %v", err)
	}
}

func TestRemoveProject(t *testing.T) {
	setupTestHome(t)

	cfg := &Config{
		Version: "v1.0.0",
		Projects: map[string]ProjectConfig{
			"toremove": {Editor: "code"},
		},
	}
	if err := cfg.Save(); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	if err := cfg.RemoveProject("toremove"); err != nil {
		t.Fatalf("RemoveProject('toremove') error: %v", err)
	}

	if _, exists := cfg.Projects["toremove"]; exists {
		t.Error("project 'toremove' still present after RemoveProject")
	}
}

func TestRemoveProject_NonExistent(t *testing.T) {
	setupTestHome(t)

	cfg := &Config{
		Version:  "v1.0.0",
		Projects: make(map[string]ProjectConfig),
	}
	if err := cfg.Save(); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	err := cfg.RemoveProject("ghost")
	if err == nil {
		t.Fatal("RemoveProject() with non-existent project should return error")
	}
	if err != os.ErrNotExist {
		t.Errorf("expected os.ErrNotExist, got %v", err)
	}
}

func TestGetProjectNames_Sorted(t *testing.T) {
	cfg := &Config{
		Projects: map[string]ProjectConfig{
			"zeta":  {},
			"alpha": {},
			"mid":   {},
		},
	}

	names := cfg.GetProjectNames()
	if len(names) != 3 {
		t.Fatalf("GetProjectNames() len = %d, want 3", len(names))
	}

	expected := []string{"alpha", "mid", "zeta"}
	for i, name := range names {
		if name != expected[i] {
			t.Errorf("names[%d] = %q, want %q", i, name, expected[i])
		}
	}
}

func TestGetProjectNames_Empty(t *testing.T) {
	cfg := &Config{
		Projects: make(map[string]ProjectConfig),
	}

	names := cfg.GetProjectNames()
	if len(names) != 0 {
		t.Errorf("GetProjectNames() len = %d, want 0", len(names))
	}
}

func TestIsProjectConfigured(t *testing.T) {
	cfg := &Config{
		Projects: map[string]ProjectConfig{
			"configured":   {Editor: "code", Commands: []string{"npm start"}},
			"editor-only":  {Editor: "cursor"},
			"cmd-only":     {Commands: []string{"go run ."}},
			"unconfigured": {},
		},
	}

	tests := []struct {
		name string
		want bool
	}{
		{"configured", true},
		{"editor-only", true},
		{"cmd-only", true},
		{"unconfigured", false},
		{"nonexistent", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cfg.IsProjectConfigured(tt.name)
			if got != tt.want {
				t.Errorf("IsProjectConfigured(%q) = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}
