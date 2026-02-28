$ErrorActionPreference = 'Stop'

$packageName = 'dev-launcher'
$toolsDir = "$(Split-Path -Parent $MyInvocation.MyCommand.Definition)"

# Remove the extracted binary and any associated files
$filesToRemove = @(
    (Join-Path $toolsDir 'dev.exe'),
    (Join-Path $toolsDir 'dev-launcher.exe'),
    (Join-Path $toolsDir 'LICENSE'),
    (Join-Path $toolsDir 'README.md')
)

foreach ($file in $filesToRemove) {
    if (Test-Path $file) {
        Write-Host "Removing $file"
        Remove-Item -Path $file -Force
    }
}

# Remove any .ignore files created during install
Get-ChildItem -Path $toolsDir -Filter '*.ignore' | ForEach-Object {
    Write-Host "Removing $($_.FullName)"
    Remove-Item -Path $_.FullName -Force
}
