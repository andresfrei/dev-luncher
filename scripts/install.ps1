# Dev Launcher - Installation Script for Windows
# https://github.com/andresfrei/dev-launcher

$ErrorActionPreference = "Stop"

# Config
$Repo = "andresfrei/dev-launcher"
$BinaryName = "dev.exe"
$InstallDir = "$env:LOCALAPPDATA\Programs\dev-launcher"

# Colors
function Write-ColorOutput($ForegroundColor) {
    $fc = $host.UI.RawUI.ForegroundColor
    $host.UI.RawUI.ForegroundColor = $ForegroundColor
    if ($args) {
        Write-Output $args
    }
    $host.UI.RawUI.ForegroundColor = $fc
}

# Logo
Write-Host @"

    ██████╗ ███████╗██╗   ██╗    ██╗      █████╗ ██╗   ██╗███╗   ██╗ ██████╗██╗  ██╗███████╗██████╗
    ██╔══██╗██╔════╝██║   ██║    ██║     ██╔══██╗██║   ██║████╗  ██║██╔════╝██║  ██║██╔════╝██╔══██╗
    ██║  ██║█████╗  ██║   ██║    ██║     ███████║██║   ██║██╔██╗ ██║██║     ███████║█████╗  ██████╔╝
    ██║  ██║██╔══╝  ╚██╗ ██╔╝    ██║     ██╔══██║██║   ██║██║╚██╗██║██║     ██╔══██║██╔══╝  ██╔══██╗
    ██████╔╝███████╗ ╚████╔╝     ███████╗██║  ██║╚██████╔╝██║ ╚████║╚██████╗██║  ██║███████╗██║  ██║
    ╚═════╝ ╚══════╝  ╚═══╝      ╚══════╝╚═╝  ╚═╝ ╚═════╝ ╚═╝  ╚═══╝ ╚═════╝╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝

    Bueno • Bonito • Barato

"@ -ForegroundColor Cyan

# Detect Architecture
$Arch = if ([Environment]::Is64BitOperatingSystem) { "amd64" } else { "386" }
Write-Host "Detected: windows/$Arch" -ForegroundColor Cyan
Write-Host ""

# Check for existing installation
$ExistingDev = Get-Command dev -ErrorAction SilentlyContinue
if ($ExistingDev) {
    Write-Host "Dev Launcher is already installed" -ForegroundColor Yellow
    $response = Read-Host "Do you want to update? (y/n)"
    if ($response -ne 'y' -and $response -ne 'Y') {
        Write-Host "Installation cancelled."
        exit 0
    }
}

# Get latest release
Write-Host "Fetching latest release..." -ForegroundColor Cyan
try {
    $Release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest"
    $LatestVersion = $Release.tag_name
    Write-Host "Latest version: $LatestVersion" -ForegroundColor Green
} catch {
    Write-Host "Could not fetch latest release. Please check your internet connection." -ForegroundColor Red
    exit 1
}

# Download
$DownloadUrl = "https://github.com/$Repo/releases/download/$LatestVersion/dev-launcher_windows_$Arch.zip"
$TempDir = New-Item -ItemType Directory -Path "$env:TEMP\dev-launcher-install" -Force
$ZipPath = "$TempDir\dev-launcher.zip"

Write-Host "Downloading from: $DownloadUrl" -ForegroundColor Cyan
try {
    Invoke-WebRequest -Uri $DownloadUrl -OutFile $ZipPath -UseBasicParsing
} catch {
    Write-Host "Download failed: $_" -ForegroundColor Red
    exit 1
}

# Extract
Write-Host "Extracting..." -ForegroundColor Cyan
Expand-Archive -Path $ZipPath -DestinationPath $TempDir -Force

# Create install directory
if (-not (Test-Path $InstallDir)) {
    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
}

# Install
Write-Host "Installing to $InstallDir..." -ForegroundColor Cyan
Move-Item -Path "$TempDir\$BinaryName" -Destination "$InstallDir\$BinaryName" -Force

# Add to PATH if not already there
$UserPath = [Environment]::GetEnvironmentVariable("PATH", "User")
if ($UserPath -notlike "*$InstallDir*") {
    Write-Host "Adding to PATH..." -ForegroundColor Cyan
    [Environment]::SetEnvironmentVariable("PATH", "$UserPath;$InstallDir", "User")
    $env:PATH = "$env:PATH;$InstallDir"
}

# Cleanup
Remove-Item -Path $TempDir -Recurse -Force

# Verify
Write-Host ""
Write-Host "✓ Dev Launcher installed successfully!" -ForegroundColor Green
Write-Host ""
Write-Host "Get started:" -ForegroundColor White
Write-Host "  dev root C:\projects    # Set your projects folder" -ForegroundColor Cyan
Write-Host "  dev scan                # Scan and add projects" -ForegroundColor Cyan
Write-Host "  dev                     # List and launch projects" -ForegroundColor Cyan
Write-Host ""
Write-Host "Note: You may need to restart your terminal for PATH changes to take effect." -ForegroundColor Yellow
