package backup

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/andresfrei/dev-launcher/internal/config"
	"github.com/andresfrei/dev-launcher/internal/i18n"
)

// setupTestEnv sets HOME to a temp dir so config and backup operations
// don't touch the real filesystem.
func setupTestEnv(t *testing.T) string {
	t.Helper()
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	i18n.Init()
	return tmpHome
}

func TestListBackups_FiltersCorrectly(t *testing.T) {
	dir := t.TempDir()

	// Files that SHOULD match: prefix "dev-launcher-" and .json extension
	matching := []string{
		"dev-launcher-backup-20240101-120000.json",
		"dev-launcher-export-20240202-130000.json",
	}
	// Files that should NOT match
	nonMatching := []string{
		"other.json",
		"short.json",
		"dev-la.json",
		"README.md",
		"dev-launcher-backup.txt", // wrong extension
	}

	for _, name := range append(matching, nonMatching...) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0644); err != nil {
			t.Fatalf("creating test file %q: %v", name, err)
		}
	}

	// Create a subdirectory that starts with "dev-launcher-" — should be skipped
	if err := os.Mkdir(filepath.Join(dir, "dev-launcher-subdir"), 0755); err != nil {
		t.Fatalf("creating test dir: %v", err)
	}

	backups, err := ListBackups(dir)
	if err != nil {
		t.Fatalf("ListBackups() error: %v", err)
	}

	if len(backups) != len(matching) {
		t.Errorf("ListBackups() returned %d entries, want %d", len(backups), len(matching))
		for _, b := range backups {
			t.Logf("  got: %s", b)
		}
	}

	// Verify each matching file is present
	for _, name := range matching {
		expected := filepath.Join(dir, name)
		found := false
		for _, b := range backups {
			if b == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected %q in results, not found", expected)
		}
	}
}

func TestListBackups_ShortFilenames_NoPanic(t *testing.T) {
	dir := t.TempDir()

	// These filenames are shorter than 13 chars (before extension).
	// The old code would panic on a slice out of bounds; this verifies the fix.
	shortNames := []string{
		"a.json",
		"ab.json",
		"dev-la.json",      // 6 chars before .json
		"dev-launche.json", // 11 chars before .json
		"x",                // no extension at all
		"",                 // we skip this, can't create empty filename
	}

	for _, name := range shortNames {
		if name == "" {
			continue
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0644); err != nil {
			t.Fatalf("creating test file %q: %v", name, err)
		}
	}

	// This must NOT panic
	backups, err := ListBackups(dir)
	if err != nil {
		t.Fatalf("ListBackups() error: %v", err)
	}

	if len(backups) != 0 {
		t.Errorf("ListBackups() returned %d entries, want 0 (none should match)", len(backups))
	}
}

func TestListBackups_EmptyDir(t *testing.T) {
	dir := t.TempDir()

	backups, err := ListBackups(dir)
	if err != nil {
		t.Fatalf("ListBackups() error: %v", err)
	}

	if len(backups) != 0 {
		t.Errorf("ListBackups() returned %d entries, want 0", len(backups))
	}
}

func TestCreate_Restore_RoundTrip(t *testing.T) {
	setupTestEnv(t)

	original := &config.Config{
		Version:  "v1.0.0-test",
		Language: "en",
		Root:     "/tmp/projects",
		Projects: map[string]config.ProjectConfig{
			"frontend": {Editor: "code", Commands: []string{"npm run dev"}},
			"backend":  {Editor: "cursor", Commands: []string{"go run ."}},
		},
	}

	destDir := t.TempDir()

	// Create backup
	backupPath, err := Create(original, destDir)
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}

	if backupPath == "" {
		t.Fatal("Create() returned empty path")
	}

	// Verify file exists
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		t.Fatalf("backup file not created at %q", backupPath)
	}

	// Restore
	restored, err := Restore(backupPath)
	if err != nil {
		t.Fatalf("Restore() error: %v", err)
	}

	// Verify fields match
	if restored.Version != original.Version {
		t.Errorf("Version = %q, want %q", restored.Version, original.Version)
	}
	if restored.Language != original.Language {
		t.Errorf("Language = %q, want %q", restored.Language, original.Language)
	}
	if restored.Root != original.Root {
		t.Errorf("Root = %q, want %q", restored.Root, original.Root)
	}
	if len(restored.Projects) != len(original.Projects) {
		t.Fatalf("Projects count = %d, want %d", len(restored.Projects), len(original.Projects))
	}

	for name, origProj := range original.Projects {
		restoredProj, ok := restored.Projects[name]
		if !ok {
			t.Errorf("project %q missing after restore", name)
			continue
		}
		if restoredProj.Editor != origProj.Editor {
			t.Errorf("project %q Editor = %q, want %q", name, restoredProj.Editor, origProj.Editor)
		}
		if len(restoredProj.Commands) != len(origProj.Commands) {
			t.Errorf("project %q Commands len = %d, want %d", name, len(restoredProj.Commands), len(origProj.Commands))
		}
	}
}

func TestGetBackupInfo(t *testing.T) {
	tmpDir := t.TempDir()

	hostname, _ := os.Hostname()
	now := time.Now()

	backupData := BackupFile{
		Metadata: BackupMetadata{
			Version:   "v2.0.0",
			CreatedAt: now,
			Hostname:  hostname,
		},
		Config: config.Config{
			Version:  "v2.0.0",
			Language: "es",
			Root:     "/home/user/dev",
			Projects: map[string]config.ProjectConfig{
				"api":      {Editor: "code"},
				"frontend": {Editor: "cursor"},
				"lib":      {},
			},
		},
	}

	data, err := json.MarshalIndent(backupData, "", "  ")
	if err != nil {
		t.Fatalf("json.MarshalIndent error: %v", err)
	}

	backupPath := filepath.Join(tmpDir, "dev-launcher-backup-20240101-120000.json")
	if err := os.WriteFile(backupPath, data, 0644); err != nil {
		t.Fatalf("WriteFile error: %v", err)
	}

	meta, projectCount, err := GetBackupInfo(backupPath)
	if err != nil {
		t.Fatalf("GetBackupInfo() error: %v", err)
	}

	if meta.Version != "v2.0.0" {
		t.Errorf("Version = %q, want %q", meta.Version, "v2.0.0")
	}
	if meta.Hostname != hostname {
		t.Errorf("Hostname = %q, want %q", meta.Hostname, hostname)
	}
	if projectCount != 3 {
		t.Errorf("projectCount = %d, want 3", projectCount)
	}
	// CreatedAt should be roughly equal (JSON round-trip loses sub-second precision)
	if meta.CreatedAt.IsZero() {
		t.Error("CreatedAt is zero, expected a timestamp")
	}
}

func TestGetBackupInfo_InvalidFile(t *testing.T) {
	tmpDir := t.TempDir()

	badPath := filepath.Join(tmpDir, "bad.json")
	if err := os.WriteFile(badPath, []byte("not json"), 0644); err != nil {
		t.Fatalf("WriteFile error: %v", err)
	}

	_, _, err := GetBackupInfo(badPath)
	if err == nil {
		t.Error("GetBackupInfo() with invalid JSON should return error")
	}
}
