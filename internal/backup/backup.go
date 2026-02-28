package backup

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/andresfrei/dev-launcher/internal/config"
	"github.com/andresfrei/dev-launcher/internal/i18n"
	"github.com/andresfrei/dev-launcher/internal/ui"
)

// BackupMetadata contiene información del backup
type BackupMetadata struct {
	Version   string    `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	Hostname  string    `json:"hostname"`
}

// BackupFile representa el archivo de backup completo
type BackupFile struct {
	Metadata BackupMetadata `json:"metadata"`
	Config   config.Config  `json:"config"`
}

// Create crea un backup de la configuración
func Create(cfg *config.Config, destPath string) (string, error) {
	t := i18n.T()

	// Si no se especifica ruta, usar la carpeta por defecto
	if destPath == "" {
		destPath = config.GetDefaultBackupDir()
	}

	// Verificar que el destino existe
	info, err := os.Stat(destPath)
	if err != nil {
		return "", fmt.Errorf("%s: %s", t.ErrInvalidPath, destPath)
	}

	// Si es un directorio, generar nombre de archivo
	var fullPath string
	if info.IsDir() {
		filename := generateBackupFilename()
		fullPath = filepath.Join(destPath, filename)
	} else {
		fullPath = destPath
	}

	// Crear estructura de backup
	hostname, _ := os.Hostname()
	backup := BackupFile{
		Metadata: BackupMetadata{
			Version:   i18n.Version,
			CreatedAt: time.Now(),
			Hostname:  hostname,
		},
		Config: *cfg,
	}

	// Serializar a JSON
	data, err := json.MarshalIndent(backup, "", "  ")
	if err != nil {
		return "", err
	}

	// Escribir archivo
	if err := os.WriteFile(fullPath, data, 0644); err != nil {
		return "", err
	}

	ui.PrintSuccess("%s %s", t.MsgBackupCreated, fullPath)

	return fullPath, nil
}

// Restore restaura la configuración desde un archivo de backup
func Restore(backupPath string) (*config.Config, error) {
	t := i18n.T()

	// Verificar que el archivo existe
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("%s: %s", t.ErrInvalidPath, backupPath)
	}

	// Leer archivo
	data, err := os.ReadFile(backupPath)
	if err != nil {
		return nil, err
	}

	// Deserializar
	var backup BackupFile
	if err := json.Unmarshal(data, &backup); err != nil {
		// Intentar como config simple (compatibilidad con backups viejos)
		var simpleCfg config.Config
		if err2 := json.Unmarshal(data, &simpleCfg); err2 != nil {
			return nil, fmt.Errorf("%s: %v", t.ErrRestoreFailed, err)
		}
		backup.Config = simpleCfg
	}

	// Guardar como configuración actual
	if err := backup.Config.Save(); err != nil {
		return nil, err
	}

	ui.PrintSuccess(t.MsgBackupRestored)
	ui.PrintMuted("  From: %s", backupPath)

	if !backup.Metadata.CreatedAt.IsZero() {
		ui.PrintMuted("  Created: %s", backup.Metadata.CreatedAt.Format("2006-01-02 15:04:05"))
	}

	return &backup.Config, nil
}

// generateBackupFilename genera un nombre único para el backup
func generateBackupFilename() string {
	timestamp := time.Now().Format("20060102-150405")
	return fmt.Sprintf("dev-launcher-backup-%s.json", timestamp)
}

// ListBackups lista los backups en una carpeta
func ListBackups(dir string) ([]string, error) {
	if dir == "" {
		dir = config.GetDefaultBackupDir()
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var backups []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		// Filtrar solo archivos de backup
		if len(name) >= 13 && name[:13] == "dev-launcher-" && filepath.Ext(name) == ".json" {
			backups = append(backups, filepath.Join(dir, name))
		}
	}

	return backups, nil
}

// GetBackupInfo obtiene información de un archivo de backup sin restaurarlo
func GetBackupInfo(backupPath string) (*BackupMetadata, int, error) {
	data, err := os.ReadFile(backupPath)
	if err != nil {
		return nil, 0, err
	}

	var backup BackupFile
	if err := json.Unmarshal(data, &backup); err != nil {
		return nil, 0, err
	}

	projectCount := len(backup.Config.Projects)

	return &backup.Metadata, projectCount, nil
}
