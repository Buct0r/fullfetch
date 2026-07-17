#
# install.ps1 — fullfetch installer for Windows
# Usage: irm https://github.com/Buct0r/fullfetch/releases/latest/download/install.ps1 | iex
#
#Requires -Version 5.1
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$REPO     = "Buct0r/fullfetch"
$BINARY   = "fullfetch.exe"
$INSTALL_DIR = Join-Path $env:LOCALAPPDATA "fullfetch"

function Info  { param([string]$Msg) Write-Host $Msg -ForegroundColor Cyan }
function Ok    { param([string]$Msg) Write-Host $Msg -ForegroundColor Green }
function Die   { param([string]$Msg) Write-Host $Msg -ForegroundColor Red; exit 1 }

# --- Arch detection ---
$arch = $env:PROCESSOR_ARCHITECTURE
switch ($arch) {
    "AMD64"   { $ARCH = "x86_64" }
    "ARM64"   { $ARCH = "arm64" }
    default   { Die "Unsupported architecture: $arch" }
}

Info "Detected: Windows $ARCH"

# --- Fetch latest release ---
Info "Fetching latest release info..."
try {
    $release = Invoke-RestMethod -Uri "https://api.github.com/repos/$REPO/releases/latest" -UseBasicParsing
    $TAG = $release.tag_name
} catch {
    Die "Could not determine latest release tag"
}
if (-not $TAG) { Die "Could not determine latest release tag" }

$VERSION = $TAG -replace '^v', ''
Info "Latest: $TAG"

# --- Download ---
$ARCHIVE = "fullfetch_Windows_${ARCH}.zip"
$URL = "https://github.com/$REPO/releases/download/$TAG/$ARCHIVE"
$CHECKSUMS_URL = "https://github.com/$REPO/releases/download/$TAG/checksums.txt"

$TMPDIR = Join-Path ([System.IO.Path]::GetTempPath()) ([System.IO.Path]::GetRandomFileName())
New-Item -ItemType Directory -Path $TMPDIR -Force | Out-Null

try {
    Info "Downloading $ARCHIVE..."
    Invoke-WebRequest -Uri $URL -OutFile (Join-Path $TMPDIR $ARCHIVE) -UseBasicParsing

    # --- Checksum verification ---
    Info "Verifying checksum..."
    Invoke-WebRequest -Uri $CHECKSUMS_URL -OutFile (Join-Path $TMPDIR "checksums.txt") -UseBasicParsing

    $checksumContent = Get-Content (Join-Path $TMPDIR "checksums.txt") -Raw
    $line = ($checksumContent -split "`n") | Where-Object { $_ -match $ARCHIVE }
    if (-not $line) { Die "Checksum not found for $ARCHIVE" }
    $EXPECTED = ($line -split '\s+')[0].Trim()

    $hash = (Get-FileHash -Path (Join-Path $TMPDIR $ARCHIVE) -Algorithm SHA256).Hash
    $ACTUAL = $hash.ToLower()

    if ($ACTUAL -ne $EXPECTED.ToLower()) {
        Die "Checksum mismatch — expected $EXPECTED, got $ACTUAL"
    }
    Ok "Checksum verified"

    # --- Extract ---
    Info "Extracting..."
    Expand-Archive -Path (Join-Path $TMPDIR $ARCHIVE) -DestinationPath $TMPDIR -Force

    $binPath = Get-ChildItem -Path $TMPDIR -Filter $BINARY -Recurse | Select-Object -First 1
    if (-not $binPath) { Die "Binary not found in archive" }

    # --- Install ---
    Info "Installing to $INSTALL_DIR..."
    New-Item -ItemType Directory -Path $INSTALL_DIR -Force | Out-Null
    Copy-Item -Path $binPath.FullName -Destination (Join-Path $INSTALL_DIR $BINARY) -Force

    # Add to PATH if not already present
    $currentPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if ($currentPath -notlike "*$INSTALL_DIR*") {
        [Environment]::SetEnvironmentVariable("Path", "$currentPath;$INSTALL_DIR", "User")
        $env:Path = "$env:Path;$INSTALL_DIR"
        Info "Added $INSTALL_DIR to user PATH"
    }

    Ok "fullfetch $VERSION installed to $INSTALL_DIR\$BINARY"

    # --- Config migration ---
    $configPath = Join-Path $env:APPDATA "fullfetch\config.json"
    $configFound = Test-Path $configPath

    if ($configFound) {
        Info "Updating config with latest features..."
        try {
            & (Join-Path $INSTALL_DIR $BINARY) -migrate 2>$null
            Ok "Config updated"
        } catch {
            Info "Run ``fullfetch -migrate`` manually to update your config"
        }
    } else {
        Info "Run ``fullfetch -gen`` to generate a user config file"
    }
} finally {
    Remove-Item -Path $TMPDIR -Recurse -Force -ErrorAction SilentlyContinue
}
