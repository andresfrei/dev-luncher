package i18n

func getEnglishTexts() *Texts {
	return &Texts{
		// General
		AppName:     "Dev Launcher",
		Slogan:      "Good • Beautiful • Affordable",
		Description: "Universal project launcher for developers",

		// Commands
		CmdRootUse:      "dev",
		CmdRootShort:    "Universal project launcher",
		CmdRootLong:     "Dev Launcher - Manage and launch your development projects from a single command",
		CmdListUse:      "list",
		CmdListShort:    "List all registered projects",
		CmdAddUse:       "add [name]",
		CmdAddShort:     "Add a project to the launcher",
		CmdRemoveUse:    "remove <name|number>",
		CmdRemoveShort:  "Remove a project from the launcher",
		CmdScanUse:      "scan",
		CmdScanShort:    "Scan root folder and select projects to add",
		CmdConfigUse:    "config <name|number>",
		CmdConfigShort:  "Configure or reconfigure a project",
		CmdBackupUse:    "backup [path]",
		CmdBackupShort:  "Backup configuration to a file",
		CmdRestoreUse:   "restore <file>",
		CmdRestoreShort: "Restore configuration from a backup file",
		CmdSetRootUse:   "root [path]",
		CmdSetRootShort: "Set the root folder for projects",

		// UI Messages
		MsgSelectProject:    "Select a project (number or name):",
		MsgNoProjects:       "No projects registered yet",
		MsgNoRoot:           "No root folder configured",
		MsgSetRootFirst:     "Set the root folder first with: dev root <path>",
		MsgProjectAdded:     "Project added successfully",
		MsgProjectRemoved:   "Project removed successfully",
		MsgProjectNotFound:  "Project not found",
		MsgConfigSaved:      "Configuration saved",
		MsgBackupCreated:    "Backup created at:",
		MsgBackupRestored:   "Configuration restored from backup",
		MsgInvalidSelection: "Invalid selection",
		MsgRootSet:          "Root folder set to:",
		MsgScanning:         "Scanning folder...",
		MsgFoundProjects:    "Found %d folders",
		MsgSelectToAdd:      "Select folders to add (space to toggle, enter to confirm):",
		MsgLaunching:        "Launching project:",
		MsgOpeningEditor:    "Opening editor...",
		MsgRunningCommand:   "Running command...",

		// Wizard
		WizardTitle:          "Project Configuration",
		WizardSelectEditor:   "Select your editor:",
		WizardEditorVSCode:   "Visual Studio Code",
		WizardEditorCursor:   "Cursor",
		WizardEditorWindsurf: "Windsurf",
		WizardEditorNone:     "None",
		WizardDetectedType:   "Detected project type:",
		WizardSelectScript:   "Select script to run:",
		WizardCustomCommand:  "Custom command",
		WizardConfigSaved:    "Configuration saved!",
		WizardRunNow:         "Run now? (y/n):",

		// Project Types
		TypeNodeJS:  "Node.js",
		TypePython:  "Python",
		TypeDotNet:  ".NET",
		TypeGo:      "Go",
		TypeRust:    "Rust",
		TypeDocker:  "Docker",
		TypeGeneric: "Generic",

		// Errors
		ErrLoadConfig:    "Error loading configuration",
		ErrSaveConfig:    "Error saving configuration",
		ErrInvalidPath:   "Invalid path",
		ErrProjectExists: "A project with this name already exists",
		ErrNoEditor:      "No editor configured",
		ErrBackupFailed:  "Backup failed",
		ErrRestoreFailed: "Restore failed",

		// Prompts
		PromptConfirm:     "Confirm?",
		PromptYes:         "y",
		PromptNo:          "n",
		PromptEnterNumber: "Enter number:",
		PromptEnterPath:   "Enter path:",
		PromptEnterName:   "Enter name:",

		// Multi-select UI
		MultiSelectToggle:  "Enter number to toggle selection",
		MultiSelectConfirm: "Enter to confirm",
		MultiSelectPrompt:  "Selection:",
	}
}
