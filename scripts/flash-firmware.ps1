# Flash cog firmware from bin/<board>/ using avrdude (fuses + hex).
param(
    [Parameter(Mandatory = $true, Position = 0)]
    [string]$Board,

    [switch]$SkipFuses
)

$ErrorActionPreference = "Stop"

function Get-RepoRoot {
    $dir = Split-Path -Parent $PSScriptRoot
    return (Resolve-Path $dir).Path
}

function Find-FirmwareProject {
    param([string]$Root, [string]$BoardName)
    foreach ($sub in @("cogs", "controllers", "power", "structure")) {
        $candidate = Join-Path $Root "boards\$sub\$BoardName\firmware"
        if (Test-Path $candidate) { return $candidate }
    }
    return $null
}

function Get-BinDir {
    param([string]$Root, [string]$BoardName)
    return Join-Path $Root "bin\$BoardName"
}

function Read-ManifestVar {
    param([string]$Path, [string]$Key)
    foreach ($line in Get-Content $Path) {
        if ($line -match "^$Key=(.*)$") { return $Matches[1].Trim() }
    }
    return ""
}

function Find-AvrDude {
    if ($env:AVRDUDE -and (Test-Path $env:AVRDUDE)) { return $env:AVRDUDE }
    $cmd = Get-Command avrdude -ErrorAction SilentlyContinue
    if ($cmd) { return $cmd.Source }
    $pioHome = if ($env:PLATFORMIO_CORE_DIR) { $env:PLATFORMIO_CORE_DIR } else { Join-Path $env:USERPROFILE ".platformio" }
    $candidate = Join-Path $pioHome "packages\tool-avrdude\bin\avrdude.exe"
    if (Test-Path $candidate) { return $candidate }
    throw "avrdude not found (install PlatformIO AVR platform or set AVRDUDE)"
}

$Root = Get-RepoRoot
$BinDir = Get-BinDir -Root $Root -BoardName $Board
$Manifest = Join-Path $BinDir "firmware.manifest"
$Hex = Join-Path $BinDir "firmware.hex"

if (-not (Test-Path $Manifest)) {
    throw "missing $Manifest (run scripts/build-firmware $Board first)"
}
if (-not (Test-Path $Hex)) {
    throw "missing $Hex (run scripts/build-firmware $Board first)"
}

$AvrDude = Find-AvrDude
$Part = Read-ManifestVar -Path $Manifest -Key "avrdude_part"
$Programmer = if ($env:AVRDUDE_PROGRAMMER) { $env:AVRDUDE_PROGRAMMER } else { Read-ManifestVar -Path $Manifest -Key "programmer" }
if (-not $Programmer) { $Programmer = "usbasp" }
$Lfuse = Read-ManifestVar -Path $Manifest -Key "lfuse"
$Hfuse = Read-ManifestVar -Path $Manifest -Key "hfuse"
$Efuse = Read-ManifestVar -Path $Manifest -Key "efuse"
$Port = if ($env:AVRDUDE_PORT) { $env:AVRDUDE_PORT } elseif ($env:UPLOAD_PORT) { $env:UPLOAD_PORT } else { "" }

$args = @("-c", $Programmer, "-p", $Part)
if ($Port) { $args += @("-P", $Port) }

Write-Host "==> avrdude: $($args -join ' ')"
Write-Host "    hex: $Hex"

if (-not $SkipFuses) {
    Write-Host "==> programming fuses (lfuse=$Lfuse hfuse=$Hfuse efuse=$Efuse)"
    & $AvrDude @args `
        "-U" "lfuse:w:${Lfuse}:m" `
        "-U" "hfuse:w:${Hfuse}:m" `
        "-U" "efuse:w:${Efuse}:m"
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}

Write-Host "==> flashing firmware"
& $AvrDude @args "-U" "flash:w:${Hex}:i"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "==> done"
