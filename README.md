# Dev Launcher 🚀

> Universal project launcher for developers

[![License](https://img.shields.io/badge/License-MIT-green)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.21+-blue?logo=go)](https://golang.org/)
[![Release](https://img.shields.io/github/v/release/andresfrei/dev-launcher)](https://github.com/andresfrei/dev-launcher/releases)

---

## ✨ What is Dev Launcher?

Dev Launcher is a CLI tool that lets you manage and launch your development projects from a single command. No more navigating through folders or remembering which command starts each project.

```bash
dev              # List all your projects
dev 1            # Launch project #1
dev my-project   # Launch by name
```

---

## 🚀 Quick Start

### Installation

**Linux / macOS:**

```bash
curl -fsSL https://raw.githubusercontent.com/andresfrei/dev-launcher/main/scripts/install.sh | bash
```

**Windows (PowerShell):**

```powershell
irm https://raw.githubusercontent.com/andresfrei/dev-launcher/main/scripts/install.ps1 | iex
```

**Go Install:**

```bash
go install github.com/andresfrei/dev-launcher/cmd/dev@latest
```

### First Setup

```bash
# 1. Set your projects root folder
dev root ~/projects

# 2. Scan and select projects to add
dev scan

# 3. Launch a project!
dev
```

---

## 📖 Commands

| Command                     | Description                     |
| --------------------------- | ------------------------------- |
| `dev`                       | List projects interactively     |
| `dev <name\|number>`        | Launch a project                |
| `dev list`                  | List all projects               |
| `dev add <name>`            | Add a project                   |
| `dev remove <name\|number>` | Remove a project                |
| `dev root [path]`           | Set projects root folder        |
| `dev scan`                  | Scan root folder for projects   |
| `dev config <name\|number>` | Configure/reconfigure a project |
| `dev backup [path]`         | Backup configuration            |
| `dev restore <file>`        | Restore from backup             |
| `dev --help`                | Show help                       |
| `dev --version`             | Show version                    |

---

## 🎯 Features

### Smart Project Detection

Dev Launcher automatically detects project types:

| Type       | Detection                            | Scripts                                      |
| ---------- | ------------------------------------ | -------------------------------------------- |
| 📦 Node.js | `package.json`                       | Reads npm scripts, detects npm/pnpm/yarn/bun |
| 🐍 Python  | `requirements.txt`, `pyproject.toml` | Django, FastAPI, Flask commands              |
| 🔷 .NET    | `*.csproj`, `*.sln`                  | `dotnet run`, `dotnet watch`                 |
| 🐹 Go      | `go.mod`                             | `go run .`, `go build`                       |
| 🦀 Rust    | `Cargo.toml`                         | `cargo run`, `cargo build`                   |
| 🐳 Docker  | `docker-compose.yml`                 | `docker-compose up`                          |

### Configuration Wizard

First time launching a project? The wizard will guide you:

```
🚀 Configuring: my-project

ℹ Detected: 📦 Node.js
  Framework: next
  Package Manager: pnpm

► Select your editor:
  [1] Visual Studio Code
  [2] Cursor
  [3] Windsurf
  [4] None

► Select script to run:
  [1] dev → next dev
  [2] build → next build
  [3] start → next start

✓ Configuration saved!
```

### Multi-language Support

- 🇺🇸 English
- 🇪🇸 Español

Language is auto-detected from your system.

---

## 📁 Configuration

Config is stored in `~/.dev-launcher/config.json`:

```json
{
  "version": "2.0.0",
  "language": "en",
  "root": "/home/user/projects",
  "projects": {
    "my-app": {
      "editor": "code",
      "commands": ["pnpm run dev"]
    },
    "api": {
      "editor": "cursor",
      "commands": ["docker-compose up"]
    }
  }
}
```

---

## 🔧 Development

### Build from source

```bash
git clone https://github.com/andresfrei/dev-launcher.git
cd dev-launcher
go build -o dev ./cmd/dev
```

### Run locally

```bash
go run ./cmd/dev
```

---

## 📄 License

MIT License - see [LICENSE](LICENSE)

---

## 👤 Author

**Andrés Frei** - [@andresfrei](https://github.com/andresfrei)

---

<div align="center">

**Made with ❤️ for developers**

</div>
