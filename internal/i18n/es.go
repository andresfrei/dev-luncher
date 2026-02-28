package i18n

func getSpanishTexts() *Texts {
	return &Texts{
		// General
		AppName:     "Dev Launcher",
		Slogan:      "Bueno • Bonito • Barato",
		Description: "Lanzador universal de proyectos para desarrolladores",

		// Commands
		CmdRootUse:      "dev",
		CmdRootShort:    "Lanzador universal de proyectos",
		CmdRootLong:     "Dev Launcher - Gestiona y lanza tus proyectos de desarrollo desde un solo comando",
		CmdListUse:      "list",
		CmdListShort:    "Lista todos los proyectos registrados",
		CmdAddUse:       "add [nombre]",
		CmdAddShort:     "Agrega un proyecto al launcher",
		CmdRemoveUse:    "remove <nombre|número>",
		CmdRemoveShort:  "Remueve un proyecto del launcher",
		CmdScanUse:      "scan",
		CmdScanShort:    "Escanea la carpeta raíz y selecciona proyectos para agregar",
		CmdConfigUse:    "config <nombre|número>",
		CmdConfigShort:  "Configura o reconfigura un proyecto",
		CmdBackupUse:    "backup [ruta]",
		CmdBackupShort:  "Crea un backup de la configuración",
		CmdRestoreUse:   "restore <archivo>",
		CmdRestoreShort: "Restaura la configuración desde un backup",
		CmdSetRootUse:   "root [ruta]",
		CmdSetRootShort: "Establece la carpeta raíz de proyectos",

		// UI Messages
		MsgSelectProject:    "Selecciona un proyecto (número o nombre):",
		MsgNoProjects:       "No hay proyectos registrados",
		MsgNoRoot:           "No hay carpeta raíz configurada",
		MsgSetRootFirst:     "Configura primero la carpeta raíz con: dev root <ruta>",
		MsgProjectAdded:     "Proyecto agregado exitosamente",
		MsgProjectRemoved:   "Proyecto removido exitosamente",
		MsgProjectNotFound:  "Proyecto no encontrado",
		MsgConfigSaved:      "Configuración guardada",
		MsgBackupCreated:    "Backup creado en:",
		MsgBackupRestored:   "Configuración restaurada desde backup",
		MsgInvalidSelection: "Selección inválida",
		MsgRootSet:          "Carpeta raíz establecida en:",
		MsgScanning:         "Escaneando carpeta...",
		MsgFoundProjects:    "Se encontraron %d carpetas",
		MsgSelectToAdd:      "Selecciona carpetas para agregar (espacio para marcar, enter para confirmar):",
		MsgLaunching:        "Lanzando proyecto:",
		MsgOpeningEditor:    "Abriendo editor...",
		MsgRunningCommand:   "Ejecutando comando...",

		// Wizard
		WizardTitle:          "Configuración del Proyecto",
		WizardSelectEditor:   "Selecciona tu editor:",
		WizardEditorVSCode:   "Visual Studio Code",
		WizardEditorCursor:   "Cursor",
		WizardEditorWindsurf: "Windsurf",
		WizardEditorNone:     "Ninguno",
		WizardDetectedType:   "Tipo de proyecto detectado:",
		WizardSelectScript:   "Selecciona el script a ejecutar:",
		WizardCustomCommand:  "Comando personalizado",
		WizardConfigSaved:    "¡Configuración guardada!",
		WizardRunNow:         "¿Ejecutar ahora? (s/n):",

		// Project Types
		TypeNodeJS:  "Node.js",
		TypePython:  "Python",
		TypeDotNet:  ".NET",
		TypeGo:      "Go",
		TypeRust:    "Rust",
		TypeDocker:  "Docker",
		TypeGeneric: "Genérico",

		// Errors
		ErrLoadConfig:    "Error al cargar la configuración",
		ErrSaveConfig:    "Error al guardar la configuración",
		ErrInvalidPath:   "Ruta inválida",
		ErrProjectExists: "Ya existe un proyecto con este nombre",
		ErrNoEditor:      "No hay editor configurado",
		ErrBackupFailed:  "Error al crear backup",
		ErrRestoreFailed: "Error al restaurar",

		// Prompts
		PromptConfirm:     "¿Confirmar?",
		PromptYes:         "s",
		PromptNo:          "n",
		PromptEnterNumber: "Ingresa número:",
		PromptEnterPath:   "Ingresa ruta:",
		PromptEnterName:   "Ingresa nombre:",

		// Multi-select UI
		MultiSelectToggle:  "Espacio + número para marcar/desmarcar",
		MultiSelectConfirm: "Enter para confirmar",
		MultiSelectPrompt:  "Selección:",
	}
}
