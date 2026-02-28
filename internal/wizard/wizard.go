package wizard

import (
	"fmt"

	"github.com/andresfrei/dev-launcher/internal/config"
	"github.com/andresfrei/dev-launcher/internal/i18n"
	"github.com/andresfrei/dev-launcher/internal/project"
	"github.com/andresfrei/dev-launcher/internal/runner"
	"github.com/andresfrei/dev-launcher/internal/ui"
)

// Editor representa un editor disponible
type Editor struct {
	Name    string
	Command string
}

// GetEditors returns the list of available editors with i18n-aware labels.
func GetEditors() []Editor {
	return []Editor{
		{Name: i18n.T().WizardEditorVSCode, Command: "code"},
		{Name: i18n.T().WizardEditorCursor, Command: "cursor"},
		{Name: i18n.T().WizardEditorWindsurf, Command: "windsurf"},
		{Name: "Zed", Command: "zed"},
		{Name: i18n.T().WizardEditorNone, Command: ""},
	}
}

// Run ejecuta el wizard de configuración para un proyecto
func Run(cfg *config.Config, projectName string) (*config.ProjectConfig, error) {
	t := i18n.T()
	projectPath := cfg.GetProjectPath(projectName)

	ui.PrintHeader(fmt.Sprintf("%s %s", t.WizardTitle, projectName))

	// Detectar tipo de proyecto
	detected := project.Detect(projectPath)

	ui.PrintInfo("%s %s %s",
		t.WizardDetectedType,
		project.GetProjectTypeIcon(detected.Type),
		project.GetProjectTypeName(detected.Type),
	)

	if detected.Framework != "" {
		ui.PrintMuted("  Framework: %s", detected.Framework)
	}
	if detected.PackageManager != "" {
		ui.PrintMuted("  Package Manager: %s", detected.PackageManager)
	}

	fmt.Println()

	// Seleccionar editor
	editor := selectEditor()

	// Seleccionar comando según el tipo de proyecto
	commands := selectCommands(detected)

	// Crear configuración
	projectConfig := &config.ProjectConfig{
		Editor:   editor,
		Commands: commands,
	}

	// Guardar
	if err := cfg.SetProject(projectName, *projectConfig); err != nil {
		return nil, err
	}

	ui.PrintSuccess(t.WizardConfigSaved)

	return projectConfig, nil
}

// selectEditor permite seleccionar el editor, mostrando cuales estan instalados
func selectEditor() string {
	t := i18n.T()
	editors := GetEditors()

	options := make([]string, len(editors))
	for i, e := range editors {
		if e.Command != "" && runner.CheckEditorInstalled(e.Command) {
			options[i] = fmt.Sprintf("%s (%s)", e.Name, IconCheck)
		} else {
			options[i] = e.Name
		}
	}

	idx := ui.PromptSelect(t.WizardSelectEditor, options)
	if idx < 0 || idx >= len(editors) {
		return ""
	}

	return editors[idx].Command
}

const IconCheck = "✓"

// selectCommands permite seleccionar uno o más comandos según el tipo de proyecto
func selectCommands(detected project.DetectedProject) []string {
	t := i18n.T()

	if len(detected.Scripts) == 0 {
		// Proyecto genérico - pedir comando manual
		cmd := ui.Prompt(t.WizardCustomCommand + ":")
		if cmd != "" {
			return []string{cmd}
		}
		return nil
	}

	// Mostrar scripts disponibles con multi-select
	options := make([]string, len(detected.Scripts)+1)
	for i, s := range detected.Scripts {
		if s.Command != "" {
			options[i] = fmt.Sprintf("%s → %s", s.Name, s.Command)
		} else {
			options[i] = s.Name
		}
	}
	options[len(detected.Scripts)] = t.WizardCustomCommand

	selected := ui.PromptMultiSelect(t.WizardSelectScript, options)

	if len(selected) == 0 {
		return nil
	}

	var commands []string
	for _, idx := range selected {
		// Comando personalizado
		if idx == len(detected.Scripts) {
			cmd := ui.Prompt(t.WizardCustomCommand + ":")
			if cmd != "" {
				commands = append(commands, cmd)
			}
			continue
		}

		script := detected.Scripts[idx]

		// Construir comando completo según package manager
		var cmd string
		switch detected.Type {
		case project.TypeNodeJS:
			pm := detected.PackageManager
			if pm == "" {
				pm = "npm"
			}
			cmd = fmt.Sprintf("%s run %s", pm, script.Name)
		default:
			cmd = script.Command
		}

		commands = append(commands, cmd)
	}

	return commands
}

// QuickSetup hace una configuración rápida sin wizard interactivo
func QuickSetup(cfg *config.Config, projectName string, editor string, command string) error {
	projectConfig := config.ProjectConfig{
		Editor: editor,
	}

	if command != "" {
		projectConfig.Commands = []string{command}
	}

	return cfg.SetProject(projectName, projectConfig)
}
