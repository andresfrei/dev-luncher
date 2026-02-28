# Dev Launcher - Smart Installation Script for Windows
# https://github.com/andresfrei/dev-launcher
#
# Usage:
#   irm https://raw.githubusercontent.com/andresfrei/dev-launcher/main/scripts/install.ps1 | iex
#   .\install.ps1                     # Auto-detect best method
#   .\install.ps1 -Method scoop       # Force a specific method
#   .\install.ps1 -Method binary      # Direct binary download
#
# Methods (priority order for auto-detect):
#   scoop   - Scoop package manager (andresfrei/scoop-bucket)
#   choco   - Chocolatey package manager
#   binary  - Direct binary download from GitHub Releases (fallback)
#   go      - Build from source via go install

param(
    [ValidateSet("auto", "scoop", "choco", "binary", "go")]
    [string]$Method = "auto"
)

$ErrorActionPreference = "Stop"

# ---------------------------------------------------------------------------
# Configuration
# ---------------------------------------------------------------------------
$Repo        = "andresfrei/dev-launcher"
$BinaryName  = "dev.exe"
$InstallDir  = "$env:LOCALAPPDATA\Programs\dev-launcher"
$ScoopBucket = "https://github.com/andresfrei/scoop-bucket"
$GoPackage   = "github.com/andresfrei/dev-launcher/cmd/dev@latest"

# ---------------------------------------------------------------------------
# Helper: colored output
# ---------------------------------------------------------------------------
function Write-Step    { param([string]$Msg) Write-Host $Msg -ForegroundColor Cyan }
function Write-Success { param([string]$Msg) Write-Host $Msg -ForegroundColor Green }
function Write-Warn    { param([string]$Msg) Write-Host $Msg -ForegroundColor Yellow }
function Write-Err     { param([string]$Msg) Write-Host $Msg -ForegroundColor Red }
function Write-Info    { param([string]$Msg) Write-Host $Msg -ForegroundColor White }

# ---------------------------------------------------------------------------
# Helper: check if a command exists
# ---------------------------------------------------------------------------
function Test-CommandExists {
    param([string]$Cmd)
    return [bool](Get-Command $Cmd -ErrorAction SilentlyContinue)
}

# ---------------------------------------------------------------------------
# ASCII art logo
# ---------------------------------------------------------------------------
Write-Host @"

    `e[36m██████╗ ███████╗██╗   ██╗    ██╗      █████╗ ██╗   ██╗███╗   ██╗ ██████╗██╗  ██╗███████╗██████╗
    ██╔══██╗██╔════╝██║   ██║    ██║     ██╔══██╗██║   ██║████╗  ██║██╔════╝██║  ██║██╔════╝██╔══██╗
    ██║  ██║█████╗  ██║   ██║    ██║     ███████║██║   ██║██╔██╗ ██║██║     ███████║█████╗  ██████╔╝
    ██║  ██║██╔══╝  ╚██╗ ██╔╝    ██║     ██╔══██║██║   ██║██║╚██╗██║██║     ██╔══██║██╔══╝  ██╔══██╗
    ██████╔╝███████╗ ╚████╔╝     ███████╗██║  ██║╚██████╔╝██║ ╚████║╚██████╗██║  ██║███████╗██║  ██║
    ╚═════╝ ╚══════╝  ╚═══╝      ╚══════╝╚═╝  ╚═╝ ╚═════╝ ╚═╝  ╚═══╝ ╚═════╝╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝`e[0m

    Bueno - Bonito - Barato

"@

# ---------------------------------------------------------------------------
# Detect architecture (amd64 / arm64)
# ---------------------------------------------------------------------------
$Arch = switch ($env:PROCESSOR_ARCHITECTURE) {
    "ARM64" { "arm64" }
    "AMD64" { "amd64" }
    default {
        if ([Environment]::Is64BitOperatingSystem) { "amd64" } else { "amd64" }
    }
}
Write-Step "Detected: windows/$Arch"
Write-Host ""

# ---------------------------------------------------------------------------
# Check for existing installation
# ---------------------------------------------------------------------------
$ExistingDev = Get-Command dev -ErrorAction SilentlyContinue
if ($ExistingDev) {
    $CurrentVersion = try { & dev version 2>$null | Select-String -Pattern 'v[\d.]+' | ForEach-Object { $_.Matches[0].Value } } catch { "unknown" }
    if (-not $CurrentVersion) { $CurrentVersion = "unknown" }
    Write-Warn "Dev Launcher is already installed ($CurrentVersion)"
    $response = Read-Host "Do you want to update? (y/n)"
    if ($response -ne 'y' -and $response -ne 'Y') {
        Write-Host "Installation cancelled."
        exit 0
    }
    Write-Host ""
}

# ---------------------------------------------------------------------------
# Auto-detect installation method (priority: scoop > choco > binary)
# ---------------------------------------------------------------------------
if ($Method -eq "auto") {
    if (Test-CommandExists "scoop") {
        $Method = "scoop"
    } elseif (Test-CommandExists "choco") {
        $Method = "choco"
    } else {
        $Method = "binary"
    }
    Write-Step "Auto-detected method: $Method"
} else {
    Write-Step "Using method: $Method"
}
Write-Host ""

# ---------------------------------------------------------------------------
# Install: Scoop
# ---------------------------------------------------------------------------
function Install-WithScoop {
    Write-Step "Installing via Scoop..."

    # Add the bucket if not already present
    $buckets = & scoop bucket list 2>$null
    if ($buckets -notmatch "andresfrei") {
        Write-Step "Adding scoop bucket: andresfrei..."
        & scoop bucket add andresfrei $ScoopBucket
        if ($LASTEXITCODE -ne 0) {
            Write-Err "Failed to add scoop bucket."
            exit 1
        }
    } else {
        Write-Step "Scoop bucket 'andresfrei' already present."
    }

    # Install or update
    if ($ExistingDev) {
        Write-Step "Updating dev-launcher..."
        & scoop update dev-launcher
    } else {
        & scoop install dev-launcher
    }

    if ($LASTEXITCODE -ne 0) {
        Write-Err "Scoop installation failed."
        exit 1
    }
}

# ---------------------------------------------------------------------------
# Install: Chocolatey
# ---------------------------------------------------------------------------
function Install-WithChoco {
    Write-Step "Installing via Chocolatey..."

    if ($ExistingDev) {
        & choco upgrade dev-launcher -y
    } else {
        & choco install dev-launcher -y
    }

    if ($LASTEXITCODE -ne 0) {
        Write-Err "Chocolatey installation failed."
        exit 1
    }
}

# ---------------------------------------------------------------------------
# Install: go install
# ---------------------------------------------------------------------------
function Install-WithGo {
    if (-not (Test-CommandExists "go")) {
        Write-Err "Go is not installed. Please install Go first: https://go.dev/dl/"
        exit 1
    }

    Write-Step "Installing via: go install $GoPackage"
    & go install $GoPackage

    if ($LASTEXITCODE -ne 0) {
        Write-Err "go install failed."
        exit 1
    }

    Write-Success "Binary installed to your GOBIN/GOPATH."
}

# ---------------------------------------------------------------------------
# Install: Direct binary download (fallback)
# ---------------------------------------------------------------------------
function Install-WithBinary {
    # Fetch latest release tag from GitHub API
    Write-Step "Fetching latest release..."
    try {
        $Release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest"
        $LatestVersion = $Release.tag_name
        Write-Success "Latest version: $LatestVersion"
    } catch {
        Write-Err "Could not fetch latest release. Please check your internet connection."
        exit 1
    }

    # Download the zip archive
    $DownloadUrl = "https://github.com/$Repo/releases/download/$LatestVersion/dev-launcher_windows_$Arch.zip"
    $TempDir = New-Item -ItemType Directory -Path "$env:TEMP\dev-launcher-install" -Force
    $ZipPath = Join-Path $TempDir "dev-launcher.zip"

    Write-Step "Downloading from: $DownloadUrl"
    try {
        Invoke-WebRequest -Uri $DownloadUrl -OutFile $ZipPath -UseBasicParsing
    } catch {
        Write-Err "Download failed: $_"
        exit 1
    }

    # Extract
    Write-Step "Extracting..."
    Expand-Archive -Path $ZipPath -DestinationPath $TempDir -Force

    # Create install directory
    if (-not (Test-Path $InstallDir)) {
        New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    }

    # Move binary into place
    Write-Step "Installing to $InstallDir..."
    Move-Item -Path (Join-Path $TempDir $BinaryName) -Destination (Join-Path $InstallDir $BinaryName) -Force

    # Add to user PATH if not already present
    $UserPath = [Environment]::GetEnvironmentVariable("PATH", "User")
    if ($UserPath -notlike "*$InstallDir*") {
        Write-Step "Adding $InstallDir to user PATH..."
        [Environment]::SetEnvironmentVariable("PATH", "$UserPath;$InstallDir", "User")
        # Also update current session so verification works
        $env:PATH = "$env:PATH;$InstallDir"
    }

    # Cleanup temp files
    Remove-Item -Path $TempDir -Recurse -Force
}

# ---------------------------------------------------------------------------
# Run the selected method
# ---------------------------------------------------------------------------
switch ($Method) {
    "scoop"  { Install-WithScoop }
    "choco"  { Install-WithChoco }
    "go"     { Install-WithGo }
    "binary" { Install-WithBinary }
}

# ---------------------------------------------------------------------------
# Verification
# ---------------------------------------------------------------------------
Write-Host ""

# Refresh command cache after install
$devCmd = Get-Command dev -ErrorAction SilentlyContinue
if ($devCmd) {
    $InstalledVersion = try { & dev version 2>$null | Select-String -Pattern 'v[\d.]+' | ForEach-Object { $_.Matches[0].Value } } catch { $null }
    if ($InstalledVersion) {
        Write-Success "Dev Launcher $InstalledVersion installed successfully!"
    } else {
        Write-Success "Dev Launcher installed successfully!"
    }
} else {
    # Binary method may need a terminal restart for PATH to take effect
    if ($Method -eq "binary" -and (Test-Path (Join-Path $InstallDir $BinaryName))) {
        Write-Success "Dev Launcher installed successfully!"
    } else {
        Write-Warn "Could not verify installation. You may need to restart your terminal."
    }
}

Write-Host ""
Write-Info "Get started:"
Write-Host "  dev root C:\projects    # Set your projects folder" -ForegroundColor Cyan
Write-Host "  dev scan                # Scan and add projects"    -ForegroundColor Cyan
Write-Host "  dev                     # List and launch projects" -ForegroundColor Cyan
Write-Host ""

if ($Method -eq "binary") {
    Write-Warn "Note: You may need to restart your terminal for PATH changes to take effect."
}
