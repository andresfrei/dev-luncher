package runner

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/andresfrei/dev-launcher/internal/config"
	"github.com/andresfrei/dev-launcher/internal/i18n"
	"github.com/andresfrei/dev-launcher/internal/ui"
)

// Run ejecuta un proyecto con su configuración
func Run(cfg *config.Config, projectName string, projectConfig config.ProjectConfig) error {
	t := i18n.T()
	projectPath := cfg.GetProjectPath(projectName)

	// Verificar que el proyecto existe
	if _, err := os.Stat(projectPath); os.IsNotExist(err) {
		return fmt.Errorf("project path does not exist: %s", projectPath)
	}

	ui.PrintHeader(fmt.Sprintf("%s %s", t.MsgLaunching, projectName))
	ui.PrintMuted("  %s", projectPath)
	fmt.Println()

	// Abrir editor si está configurado
	if projectConfig.Editor != "" {
		ui.PrintInfo(t.MsgOpeningEditor)
		if err := openEditor(projectConfig.Editor, projectPath); err != nil {
			ui.PrintWarning("Could not open editor: %v", err)
		}
	}

	// Ejecutar comandos
	if len(projectConfig.Commands) > 0 {
		ui.PrintInfo(t.MsgRunningCommand)
		fmt.Println()

		for _, cmd := range projectConfig.Commands {
			if err := runCommand(cmd, projectPath); err != nil {
				return err
			}
		}
	}

	return nil
}

// openEditor abre el editor en la ruta especificada
func openEditor(editor, path string) error {
	cmd := exec.Command(editor, path)
	cmd.Dir = path

	// No esperamos a que termine el editor
	return cmd.Start()
}

// runCommand ejecuta un comando en el directorio especificado
func runCommand(command, workDir string) error {
	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", command)
	} else {
		cmd = exec.Command("sh", "-c", command)
	}

	cmd.Dir = workDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	return cmd.Run()
}

// OpenInTerminal abre una nueva terminal en el directorio del proyecto
func OpenInTerminal(projectPath string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		// Windows Terminal o cmd
		cmd = exec.Command("cmd", "/C", "start", "cmd", "/K", fmt.Sprintf("cd /d %s", projectPath))
	case "darwin":
		// macOS - abrir Terminal.app
		script := fmt.Sprintf(`tell application "Terminal" to do script "cd '%s'"`, projectPath)
		cmd = exec.Command("osascript", "-e", script)
	default:
		// Linux - intentar varios terminales
		terminals := []struct {
			name string
			args []string
		}{
			{"gnome-terminal", []string{"--working-directory=" + projectPath}},
			{"konsole", []string{"--workdir", projectPath}},
			{"xfce4-terminal", []string{"--working-directory=" + projectPath}},
			{"xterm", []string{"-e", fmt.Sprintf("cd '%s' && $SHELL", projectPath)}},
		}

		for _, term := range terminals {
			if _, err := exec.LookPath(term.name); err == nil {
				cmd = exec.Command(term.name, term.args...)
				break
			}
		}

		if cmd == nil {
			return fmt.Errorf("no terminal emulator found")
		}
	}

	return cmd.Start()
}

// CheckEditorInstalled verifica si un editor está instalado
func CheckEditorInstalled(editor string) bool {
	_, err := exec.LookPath(editor)
	return err == nil
}

// GetAvailableEditors retorna los editores instalados
func GetAvailableEditors() []string {
	editors := []string{"code", "cursor", "windsurf", "zed", "subl", "atom", "vim", "nvim", "nano"}
	var available []string

	for _, e := range editors {
		if CheckEditorInstalled(e) {
			available = append(available, e)
		}
	}

	return available
}
