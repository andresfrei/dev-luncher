# Dev Launcher

> Universal project launcher for developers

[![License](https://img.shields.io/badge/License-MIT-green)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.21+-blue?logo=go)](https://golang.org/)
[![Release](https://img.shields.io/github/v/release/andresfrei/dev-launcher)](https://github.com/andresfrei/dev-launcher/releases)
[![CI](https://github.com/andresfrei/dev-launcher/actions/workflows/ci.yml/badge.svg)](https://github.com/andresfrei/dev-launcher/actions/workflows/ci.yml)

---

## What is Dev Launcher?

Dev Launcher is a CLI tool that lets you manage and launch your development projects from a single command. No more navigating through folders or remembering which command starts each project.

```bash
dev              # List all your projects
dev 1            # Launch project #1
dev my-project   # Launch by name
```

---

## Installation

### Quick Install (Recommended)

The install scripts auto-detect the best method for your system.

**Linux / macOS:**

```bash
curl -fsSL https://raw.githubusercontent.com/andresfrei/dev-launcher/main/scripts/install.sh | bash
```

**Windows (PowerShell):**

```powershell
irm https://raw.githubusercontent.com/andresfrei/dev-launcher/main/scripts/install.ps1 | iex
```

### Homebrew (macOS / Linux)

```bash
brew install andresfrei/tap/dev-launcher
```

### Scoop (Windows)

```powershell
scoop bucket add andresfrei https://github.com/andresfrei/scoop-bucket
scoop install dev-launcher
```

### Chocolatey (Windows)

```powershell
choco install dev-launcher
```

### Debian / Ubuntu (.deb)

Download the `.deb` package from the [latest release](https://github.com/andresfrei/dev-launcher/releases/latest):

```bash
curl -LO https://github.com/andresfrei/dev-launcher/releases/latest/download/dev-launcher_linux_amd64.deb
sudo dpkg -i dev-launcher_linux_amd64.deb
```

### Fedora / RHEL (.rpm)

Download the `.rpm` package from the [latest release](https://github.com/andresfrei/dev-launcher/releases/latest):

```bash
curl -LO https://github.com/andresfrei/dev-launcher/releases/latest/download/dev-launcher_linux_amd64.rpm
sudo rpm -i dev-launcher_linux_amd64.rpm
```

### Binary Download

Download the pre-built binary for your platform from the [releases page](https://github.com/andresfrei/dev-launcher/releases/latest):

| OS      | Architecture | File                                    |
| ------- | ------------ | --------------------------------------- |
| Linux   | x86_64       | `dev-launcher_linux_amd64.tar.gz`       |
| Linux   | ARM64        | `dev-launcher_linux_arm64.tar.gz`       |
| macOS   | x86_64       | `dev-launcher_darwin_amd64.tar.gz`      |
| macOS   | Apple Silicon| `dev-launcher_darwin_arm64.tar.gz`      |
| Windows | x86_64       | `dev-launcher_windows_amd64.zip`        |
| Windows | ARM64        | `dev-launcher_windows_arm64.zip`        |

Extract and move the `dev` binary to a directory in your `PATH`.

### Go Install

Requires Go 1.21+:

```bash
go install github.com/andresfrei/dev-launcher/cmd/dev@latest
```

---

## Quick Start

```bash
# 1. Set your projects root folder
dev root ~/projects

# 2. Scan and select projects to add
dev scan

# 3. Launch a project!
dev
```

---

## Commands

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

## Features

### Smart Project Detection

Dev Launcher automatically detects project types:

| Type       | Detection                            | Scripts                                      |
| ---------- | ------------------------------------ | -------------------------------------------- |
| Node.js    | `package.json`                       | Reads npm scripts, detects npm/pnpm/yarn/bun |
| Python     | `requirements.txt`, `pyproject.toml` | Django, FastAPI, Flask commands               |
| .NET       | `*.csproj`, `*.sln`                  | `dotnet run`, `dotnet watch`                 |
| Go         | `go.mod`                             | `go run .`, `go build`                       |
| Rust       | `Cargo.toml`                         | `cargo run`, `cargo build`                   |
| Docker     | `docker-compose.yml`                 | `docker-compose up`                          |

### Configuration Wizard

First time launching a project? The wizard will guide you:

```
Configuring: my-project

Detected: Node.js
  Framework: next
  Package Manager: pnpm

Select your editor:
  [1] Visual Studio Code
  [2] Cursor
  [3] Windsurf
  [4] None

Select script to run:
  [1] dev -> next dev
  [2] build -> next build
  [3] start -> next start

Configuration saved!
```

### Multi-language Support

- English
- Spanish (Espanol)

Language is auto-detected from your system locale.

---

## Configuration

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

## Development

### Build from source

```bash
git clone https://github.com/andresfrei/dev-launcher.git
cd dev-launcher
go build -o dev ./cmd/dev
```

### Build with version injection

```bash
go build -ldflags "-X main.version=v2.0.0" -o dev ./cmd/dev
```

### Run locally

```bash
go run ./cmd/dev
```

### Run tests

```bash
go test ./...
```

### Run tests with race detection

```bash
go test -race ./...
```

### Lint

```bash
go vet ./...
```

### Creating a release

Releases are automated via GitHub Actions and [GoReleaser](https://goreleaser.com/). To create a new release:

```bash
# 1. Create and push a version tag
git tag v2.1.0
git push origin v2.1.0

# 2. GitHub Actions will automatically:
#    - Compile binaries for all platforms (Linux, macOS, Windows)
#    - Create .deb, .rpm, and .apk packages
#    - Publish a GitHub Release with all artifacts
#    - Update the Homebrew tap and Scoop bucket
```

> **Note:** Do not create releases manually. Always use git tags to trigger the automated release pipeline.

---

## License

MIT License - see [LICENSE](LICENSE)

---

## Author

**Andres Frei** - [@andresfrei](https://github.com/andresfrei)
