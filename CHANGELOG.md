# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [2.0.0] - 2026-02-28

### Added

- CLI entry point with Cobra subcommands: `list`, `add`, `remove`, `scan`, `config`, `root`, `backup`, `restore`
- Smart project detection for Node.js, Python, .NET, Go, Rust, and Docker
- Interactive configuration wizard with editor and script selection
- Multi-language support (English and Spanish) with automatic system locale detection
- Configuration backup and restore functionality
- Project scanning from a root directory with type auto-detection
- Multi-platform install scripts (`scripts/install.sh` for Linux/macOS, `scripts/install.ps1` for Windows)
- Install script auto-detection of best method (brew, scoop, choco, deb, rpm, binary, go)
- Chocolatey package (`scripts/choco/`)
- GoReleaser configuration for automated multi-platform releases (Linux, macOS, Windows; amd64, arm64)
- Homebrew tap and Scoop bucket integration via GoReleaser
- Native packages: `.deb`, `.rpm`, `.apk` via GoReleaser nfpms
- GitHub Actions CI workflow (test, vet, build on push/PR)
- GitHub Actions Release workflow (GoReleaser on tag push)
- Version injection via ldflags with fallback to hardcoded version
- Unit tests for config, backup, and project packages (35 tests)

### Fixed

- Panic on short filenames in `backup.ListBackups` when filename is shorter than expected prefix
- Nil pointer dereference in config operations when projects map is uninitialized
- Project scanner following symlinks into infinite loops
- Missing error handling in wizard when user cancels selection
- Race condition in i18n initialization when accessed concurrently
- Scanner not detecting Docker Compose v2 files (`compose.yaml` vs `docker-compose.yml`)
- Backup restore not validating JSON structure before overwriting config
- Config `SetRoot` not expanding `~` to home directory
- Editor launch failing silently when editor binary is not in PATH
- Runner not quoting paths with spaces in shell commands
- Project names with special characters causing config file corruption
- Scan results not sorted alphabetically
- Multi-select UI not handling empty selection gracefully

[Unreleased]: https://github.com/andresfrei/dev-launcher/compare/v2.0.0...HEAD
[2.0.0]: https://github.com/andresfrei/dev-launcher/releases/tag/v2.0.0
