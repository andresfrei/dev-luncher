package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"

	"github.com/andresfrei/dev-launcher/internal/i18n"
)

const (
	ConfigDir  = ".dev-launcher"
	ConfigFile = "config.json"
)

// ProjectConfig representa la configuración de un proyecto individual
type ProjectConfig struct {
	Editor   string   `json:"editor,omitempty"`   // code, cursor, windsurf, none
	Commands []string `json:"commands,omitempty"` // Comandos a ejecutar
}

// Config representa la configuración global
type Config struct {
	Version  string                   `json:"version"`
	Language string                   `json:"language"` // en, es
	Root     string                   `json:"root"`     // Carpeta raíz de proyectos
	Projects map[string]ProjectConfig `json:"projects"` // Mapa de proyectos configurados
}

// GetConfigDir retorna la ruta del directorio de configuración
func GetConfigDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ConfigDir)
}

// GetConfigPath retorna la ruta completa del archivo de configuración
func GetConfigPath() string {
	return filepath.Join(GetConfigDir(), ConfigFile)
}

// GetDefaultBackupDir retorna la carpeta por defecto para backups
func GetDefaultBackupDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}

	// En Windows: Documents, en otros: home
	if runtime.GOOS == "windows" {
		docs := filepath.Join(home, "Documents")
		if _, err := os.Stat(docs); err == nil {
			return docs
		}
	}

	return home
}

// Load carga la configuración desde el archivo
func Load() (*Config, error) {
	configPath := GetConfigPath()

	// Si no existe, crear configuración por defecto
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return createDefault()
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Asegurar que Projects no sea nil
	if cfg.Projects == nil {
		cfg.Projects = make(map[string]ProjectConfig)
	}

	return &cfg, nil
}

// Save guarda la configuración al archivo
func (c *Config) Save() error {
	configDir := GetConfigDir()

	// Crear directorio si no existe
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(GetConfigPath(), data, 0644)
}

// createDefault crea una configuración por defecto
func createDefault() (*Config, error) {
	cfg := &Config{
		Version:  i18n.Version,
		Language: detectLanguage(),
		Root:     "",
		Projects: make(map[string]ProjectConfig),
	}

	if err := cfg.Save(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// detectLanguage detecta el idioma del sistema
func detectLanguage() string {
	langVars := []string{"LANG", "LANGUAGE", "LC_ALL", "LC_MESSAGES"}

	for _, v := range langVars {
		if lang := os.Getenv(v); lang != "" {
			if len(lang) >= 2 {
				prefix := lang[:2]
				if prefix == "es" {
					return "es"
				}
			}
		}
	}

	return "en"
}

// SetRoot establece la carpeta raíz
func (c *Config) SetRoot(path string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	// Verificar que existe y es directorio
	info, err := os.Stat(absPath)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return os.ErrNotExist
	}

	c.Root = absPath
	return c.Save()
}

// AddProject agrega un proyecto
func (c *Config) AddProject(name string) error {
	if _, exists := c.Projects[name]; exists {
		return os.ErrExist
	}

	c.Projects[name] = ProjectConfig{}
	return c.Save()
}

// RemoveProject remueve un proyecto
func (c *Config) RemoveProject(name string) error {
	if _, exists := c.Projects[name]; !exists {
		return os.ErrNotExist
	}

	delete(c.Projects, name)
	return c.Save()
}

// GetProject obtiene la configuración de un proyecto
func (c *Config) GetProject(name string) (ProjectConfig, bool) {
	proj, exists := c.Projects[name]
	return proj, exists
}

// SetProject establece la configuración de un proyecto
func (c *Config) SetProject(name string, config ProjectConfig) error {
	c.Projects[name] = config
	return c.Save()
}

// GetProjectPath retorna la ruta completa de un proyecto
func (c *Config) GetProjectPath(name string) string {
	if c.Root == "" {
		return ""
	}
	return filepath.Join(c.Root, name)
}

// GetProjectNames retorna la lista de nombres de proyectos
func (c *Config) GetProjectNames() []string {
	names := make([]string, 0, len(c.Projects))
	for name := range c.Projects {
		names = append(names, name)
	}
	return names
}

// IsProjectConfigured verifica si un proyecto tiene configuración completa
func (c *Config) IsProjectConfigured(name string) bool {
	proj, exists := c.Projects[name]
	if !exists {
		return false
	}
	return proj.Editor != "" || len(proj.Commands) > 0
}
