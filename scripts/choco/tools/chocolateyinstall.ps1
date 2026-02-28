$ErrorActionPreference = 'Stop'

$packageName = 'dev-launcher'
$version = $env:ChocolateyPackageVersion

# Determine architecture
if ([System.Environment]::Is64BitOperatingSystem) {
    $arch = 'amd64'
} else {
    $arch = '386'
}

$url = "https://github.com/andresfrei/dev-launcher/releases/download/v$version/dev-launcher_windows_$arch.zip"
$toolsDir = "$(Split-Path -Parent $MyInvocation.MyCommand.Definition)"

$packageArgs = @{
    packageName    = $packageName
    unzipLocation  = $toolsDir
    url            = $url
    checksum       = ''
    checksumType   = 'sha256'
    checksum64     = ''
    checksumType64 = 'sha256'
}

Install-ChocolateyZipPackage @packageArgs

# Rename the binary so Chocolatey creates a shim named "dev"
$exePath = Join-Path $toolsDir 'dev-launcher.exe'
$shimPath = Join-Path $toolsDir 'dev.exe'

if (Test-Path $exePath) {
    if (Test-Path $shimPath) {
        Remove-Item $shimPath -Force
    }
    Rename-Item -Path $exePath -NewName 'dev.exe'
}

# Ignore any other executables that shouldn't become shims
$ignoreFiles = Get-ChildItem -Path $toolsDir -Filter '*.exe' | Where-Object { $_.Name -ne 'dev.exe' }
foreach ($file in $ignoreFiles) {
    $ignorePath = "$($file.FullName).ignore"
    Set-Content -Path $ignorePath -Value ''
}
