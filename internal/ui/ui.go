package ui

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/andresfrei/dev-launcher/internal/i18n"
	"github.com/fatih/color"
)

// Colores predefinidos
var (
	ColorSuccess = color.New(color.FgGreen)
	ColorError   = color.New(color.FgRed)
	ColorWarning = color.New(color.FgYellow)
	ColorInfo    = color.New(color.FgCyan)
	ColorMuted   = color.New(color.FgHiBlack)
	ColorBold    = color.New(color.Bold)
	ColorHeader  = color.New(color.FgCyan, color.Bold)
	ColorIndex   = color.New(color.FgYellow)
	ColorName    = color.New(color.FgWhite, color.Bold)
)

// Icons
const (
	IconSuccess  = "✓"
	IconError    = "✗"
	IconWarning  = "⚠"
	IconInfo     = "ℹ"
	IconProject  = "📁"
	IconRocket   = "🚀"
	IconConfig   = "⚙"
	IconEditor   = "📝"
	IconFolder   = "📂"
	IconCheck    = "✔"
	IconUncheck  = "○"
	IconArrow    = "►"
	IconDot      = "•"
)

// PrintLogo muestra el logo del programa
func PrintLogo() {
	logo := `
    ██████╗ ███████╗██╗   ██╗    ██╗      █████╗ ██╗   ██╗███╗   ██╗ ██████╗██╗  ██╗███████╗██████╗
    ██╔══██╗██╔════╝██║   ██║    ██║     ██╔══██╗██║   ██║████╗  ██║██╔════╝██║  ██║██╔════╝██╔══██╗
    ██║  ██║█████╗  ██║   ██║    ██║     ███████║██║   ██║██╔██╗ ██║██║     ███████║█████╗  ██████╔╝
    ██║  ██║██╔══╝  ╚██╗ ██╔╝    ██║     ██╔══██║██║   ██║██║╚██╗██║██║     ██╔══██║██╔══╝  ██╔══██╗
    ██████╔╝███████╗ ╚████╔╝     ███████╗██║  ██║╚██████╔╝██║ ╚████║╚██████╗██║  ██║███████╗██║  ██║
    ╚═════╝ ╚══════╝  ╚═══╝      ╚══════╝╚═╝  ╚═╝ ╚═════╝ ╚═╝  ╚═══╝ ╚═════╝╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝`
	ColorInfo.Println(logo)
	fmt.Printf("\n    %s - %s\n\n", i18n.Version, i18n.T().Slogan)
}

// PrintHeader imprime un encabezado
func PrintHeader(text string) {
	fmt.Println()
	ColorHeader.Printf("%s %s\n", IconFolder, text)
	ColorMuted.Println(strings.Repeat("─", 50))
}

// PrintSuccess imprime un mensaje de éxito
func PrintSuccess(format string, args ...interface{}) {
	ColorSuccess.Printf("%s ", IconSuccess)
	fmt.Printf(format+"\n", args...)
}

// PrintError imprime un mensaje de error
func PrintError(format string, args ...interface{}) {
	ColorError.Printf("%s ", IconError)
	fmt.Printf(format+"\n", args...)
}

// PrintWarning imprime una advertencia
func PrintWarning(format string, args ...interface{}) {
	ColorWarning.Printf("%s ", IconWarning)
	fmt.Printf(format+"\n", args...)
}

// PrintInfo imprime información
func PrintInfo(format string, args ...interface{}) {
	ColorInfo.Printf("%s ", IconInfo)
	fmt.Printf(format+"\n", args...)
}

// PrintMuted imprime texto en gris
func PrintMuted(format string, args ...interface{}) {
	ColorMuted.Printf(format+"\n", args...)
}

// PrintProjectItem imprime un item de proyecto en la lista
func PrintProjectItem(index int, name string, configured bool) {
	icon := IconUncheck
	if configured {
		icon = IconCheck
		ColorSuccess.Print(icon + " ")
	} else {
		ColorMuted.Print(icon + " ")
	}

	ColorIndex.Printf("[%d] ", index)
	ColorName.Println(name)
}

// PrintProjectList imprime la lista de proyectos
func PrintProjectList(projects []string, configured map[string]bool) {
	if len(projects) == 0 {
		PrintWarning("No hay proyectos registrados")
		return
	}

	for i, name := range projects {
		isConfigured := configured[name]
		PrintProjectItem(i+1, name, isConfigured)
	}
	fmt.Println()
}

// Prompt solicita entrada del usuario
func Prompt(message string) string {
	ColorInfo.Printf("%s ", IconArrow)
	fmt.Print(message + " ")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

// PromptConfirm solicita confirmación sí/no
func PromptConfirm(message string, defaultYes bool) bool {
	options := "(y/n)"
	if defaultYes {
		options = "(Y/n)"
	} else {
		options = "(y/N)"
	}

	input := Prompt(fmt.Sprintf("%s %s:", message, options))
	input = strings.ToLower(input)

	if input == "" {
		return defaultYes
	}

	return input == "y" || input == "yes" || input == "s" || input == "si" || input == "sí"
}

// PromptSelect solicita selección de una lista
func PromptSelect(message string, options []string) int {
	fmt.Println()
	for i, opt := range options {
		ColorIndex.Printf("  [%d] ", i+1)
		fmt.Println(opt)
	}
	fmt.Println()

	input := Prompt(message)

	// Intentar como número
	if num, err := strconv.Atoi(input); err == nil {
		if num >= 1 && num <= len(options) {
			return num - 1
		}
	}

	// Intentar como nombre
	input = strings.ToLower(input)
	for i, opt := range options {
		if strings.ToLower(opt) == input {
			return i
		}
	}

	return -1
}

// PromptMultiSelect permite selección múltiple con espacios
func PromptMultiSelect(message string, options []string) []int {
	selected := make(map[int]bool)

	for {
		ClearScreen()
		PrintHeader(message)

		for i, opt := range options {
			icon := IconUncheck
			if selected[i] {
				icon = IconCheck
				ColorSuccess.Printf("  %s ", icon)
			} else {
				ColorMuted.Printf("  %s ", icon)
			}
			ColorIndex.Printf("[%d] ", i+1)
			fmt.Println(opt)
		}

		fmt.Println()
		ColorMuted.Println("  Espacio + número para marcar/desmarcar")
		ColorMuted.Println("  Enter para confirmar")
		fmt.Println()

		input := Prompt("Selección:")

		if input == "" {
			break
		}

		// Toggle selección
		if num, err := strconv.Atoi(strings.TrimSpace(input)); err == nil {
			idx := num - 1
			if idx >= 0 && idx < len(options) {
				selected[idx] = !selected[idx]
			}
		}
	}

	var result []int
	for i := range options {
		if selected[i] {
			result = append(result, i)
		}
	}
	return result
}

// ClearScreen limpia la pantalla
func ClearScreen() {
	fmt.Print("\033[H\033[2J")
}

// PrintDivider imprime una línea divisoria
func PrintDivider() {
	ColorMuted.Println(strings.Repeat("─", 50))
}
