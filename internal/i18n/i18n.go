package i18n

import (
	"os"
	"strings"
)

// Language representa el idioma actual
type Language string

const (
	English Language = "en"
	Spanish Language = "es"
)

// Version centralizada de la aplicación
const Version = "v2.0.0"

// Texts contiene todas las traducciones
type Texts struct {
	// General
	AppName     string
	Slogan      string
	Description string

	// Commands
	CmdRootUse      string
	CmdRootShort    string
	CmdRootLong     string
	CmdListUse      string
	CmdListShort    string
	CmdAddUse       string
	CmdAddShort     string
	CmdRemoveUse    string
	CmdRemoveShort  string
	CmdScanUse      string
	CmdScanShort    string
	CmdConfigUse    string
	CmdConfigShort  string
	CmdBackupUse    string
	CmdBackupShort  string
	CmdRestoreUse   string
	CmdRestoreShort string
	CmdSetRootUse   string
	CmdSetRootShort string

	// UI Messages
	MsgSelectProject    string
	MsgNoProjects       string
	MsgNoRoot           string
	MsgSetRootFirst     string
	MsgProjectAdded     string
	MsgProjectRemoved   string
	MsgProjectNotFound  string
	MsgConfigSaved      string
	MsgBackupCreated    string
	MsgBackupRestored   string
	MsgInvalidSelection string
	MsgRootSet          string
	MsgScanning         string
	MsgFoundProjects    string
	MsgSelectToAdd      string
	MsgLaunching        string
	MsgOpeningEditor    string
	MsgRunningCommand   string

	// Wizard
	WizardTitle          string
	WizardSelectEditor   string
	WizardEditorVSCode   string
	WizardEditorCursor   string
	WizardEditorWindsurf string
	WizardEditorNone     string
	WizardDetectedType   string
	WizardSelectScript   string
	WizardCustomCommand  string
	WizardConfigSaved    string
	WizardRunNow         string

	// Project Types
	TypeNodeJS  string
	TypePython  string
	TypeDotNet  string
	TypeGo      string
	TypeRust    string
	TypeDocker  string
	TypeGeneric string

	// Errors
	ErrLoadConfig    string
	ErrSaveConfig    string
	ErrInvalidPath   string
	ErrProjectExists string
	ErrNoEditor      string
	ErrBackupFailed  string
	ErrRestoreFailed string

	// Prompts
	PromptConfirm     string
	PromptYes         string
	PromptNo          string
	PromptEnterNumber string
	PromptEnterPath   string
	PromptEnterName   string

	// Multi-select UI
	MultiSelectToggle  string
	MultiSelectConfirm string
	MultiSelectPrompt  string
}

var currentLang Language
var currentTexts *Texts

// Init inicializa el sistema i18n detectando el idioma del sistema
func Init() {
	lang := detectSystemLanguage()
	SetLanguage(lang)
}

// SetLanguage establece el idioma
func SetLanguage(lang Language) {
	currentLang = lang
	switch lang {
	case Spanish:
		currentTexts = getSpanishTexts()
	default:
		currentTexts = getEnglishTexts()
	}
}

// GetLanguage retorna el idioma actual
func GetLanguage() Language {
	return currentLang
}

// T retorna los textos actuales
func T() *Texts {
	if currentTexts == nil {
		Init()
	}
	return currentTexts
}

// detectSystemLanguage detecta el idioma del sistema operativo
func detectSystemLanguage() Language {
	// Intentar variables de entorno comunes
	langEnvVars := []string{"LANG", "LANGUAGE", "LC_ALL", "LC_MESSAGES"}

	for _, envVar := range langEnvVars {
		if lang := os.Getenv(envVar); lang != "" {
			lang = strings.ToLower(lang)
			if strings.HasPrefix(lang, "es") {
				return Spanish
			}
			if strings.HasPrefix(lang, "en") {
				return English
			}
		}
	}

	// Windows: intentar con otras variables
	if lang := os.Getenv("LANG"); lang == "" {
		// En Windows, podemos intentar detectar de otra manera
		// Por ahora, default a inglés
	}

	return English
}
