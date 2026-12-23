# Shared helpers for cog firmware build/flash scripts.
$script:BoardFirmwareLibDir = Split-Path -Parent $MyInvocation.MyCommand.Path

function Get-BoardFirmwareRoot {
    $root = Split-Path -Parent (Split-Path -Parent $script:BoardFirmwareLibDir)
    return (Resolve-Path $root).Path
}

function Find-FirmwareProject {
    param(
        [string]$Root,
        [string]$Board
    )
    foreach ($sub in @("cogs", "controllers", "power", "structure")) {
        $candidate = Join-Path $Root "boards\$sub\$Board\firmware"
        if (Test-Path -LiteralPath $candidate) {
            return $candidate
        }
    }
    return $null
}

function Get-FirmwareObjDir {
    param([string]$Board)
    return (Join-Path (Get-BoardFirmwareRoot) "obj\$Board\firmware")
}

function Get-FirmwareBinDir {
    param([string]$Board)
    return (Join-Path (Get-BoardFirmwareRoot) "bin\$Board")
}

function Get-FirmwareHexPath {
    param([string]$Board)
    return (Join-Path (Get-FirmwareBinDir -Board $Board) "firmware.hex")
}

function Get-FirmwareManifestPath {
    param([string]$Board)
    return (Join-Path (Get-FirmwareBinDir -Board $Board) "firmware.manifest")
}

function Read-ManifestVar {
    param(
        [string]$Path,
        [string]$Key
    )
    foreach ($line in Get-Content -LiteralPath $Path) {
        if ($line -match "^$([regex]::Escape($Key))=(.*)$") {
            return $Matches[1].Trim()
        }
    }
    return ""
}

function Get-PlatformIoIniValue {
    param(
        [string]$IniPath,
        [string]$Pattern
    )
    if (-not (Test-Path -LiteralPath $IniPath)) { return "" }
    foreach ($line in Get-Content -LiteralPath $IniPath) {
        if ($line -match $Pattern) {
            $val = $Matches[1].Trim()
            $val = ($val -replace '\s*;.*$', '').Trim()
            return $val
        }
    }
    return ""
}

function Write-FirmwareManifest {
    param(
        [string]$Board,
        [string]$ProjectDir,
        [string]$EnvName = "attiny85"
    )
    $binDir = Get-FirmwareBinDir -Board $Board
    $manifest = Get-FirmwareManifestPath -Board $Board
    $ini = Join-Path $ProjectDir "platformio.ini"
    if (-not (Test-Path -LiteralPath $binDir)) {
        New-Item -ItemType Directory -Path $binDir -Force | Out-Null
    }

    $lfuse = Get-PlatformIoIniValue -IniPath $ini -Pattern '^\s*board_fuses\.lfuse\s*=\s*(.+)$'
    $hfuse = Get-PlatformIoIniValue -IniPath $ini -Pattern '^\s*board_fuses\.hfuse\s*=\s*(.+)$'
    $efuse = Get-PlatformIoIniValue -IniPath $ini -Pattern '^\s*board_fuses\.efuse\s*=\s*(.+)$'

    $mcu = Get-PlatformIoIniValue -IniPath $ini -Pattern '^\s*board_build\.mcu\s*=\s*(.+)$'
    if (-not $mcu) {
        $mcu = Get-PlatformIoIniValue -IniPath $ini -Pattern '^\s*board\s*=\s*(.+)$'
    }
    if (-not $mcu) { $mcu = "attiny85" }

    $part = if ($mcu -eq "attiny85") { "t85" } else { $mcu }

    $programmer = Get-PlatformIoIniValue -IniPath $ini -Pattern '^\s*upload_protocol\s*=\s*(.+)$'
    if (-not $programmer) { $programmer = "usbasp" }

    @"
board=$Board
env=$EnvName
mcu=$mcu
avrdude_part=$part
programmer=$programmer
lfuse=$lfuse
hfuse=$hfuse
efuse=$efuse
hex=firmware.hex
elf=firmware.elf
"@ | Set-Content -LiteralPath $manifest -Encoding utf8
}

function Get-FirmwareBuildDir {
    param(
        [string]$ObjDir,
        [string]$EnvName = "attiny85"
    )
    foreach ($candidate in @(
        (Join-Path $ObjDir "build\$EnvName"),
        (Join-Path $ObjDir $EnvName)
    )) {
        if (Test-Path -LiteralPath (Join-Path $candidate "firmware.hex")) {
            return $candidate
        }
    }
    return $null
}

function Copy-FirmwareArtifacts {
    param(
        [string]$Board,
        [string]$ObjDir,
        [string]$EnvName = "attiny85"
    )
    $binDir = Get-FirmwareBinDir -Board $Board
    $buildDir = Get-FirmwareBuildDir -ObjDir $ObjDir -EnvName $EnvName
    if (-not (Test-Path -LiteralPath $binDir)) {
        New-Item -ItemType Directory -Path $binDir -Force | Out-Null
    }
    if (-not $buildDir) {
        throw "missing firmware.hex under $ObjDir (run build-firmware first)"
    }
    Copy-Item -LiteralPath (Join-Path $buildDir "firmware.hex") -Destination (Join-Path $binDir "firmware.hex") -Force
    $elf = Join-Path $buildDir "firmware.elf"
    if (Test-Path -LiteralPath $elf) {
        Copy-Item -LiteralPath $elf -Destination (Join-Path $binDir "firmware.elf") -Force
    }
}

function Find-AvrDude {
    if ($env:AVRDUDE -and (Test-Path -LiteralPath $env:AVRDUDE)) {
        return $env:AVRDUDE
    }
    $cmd = Get-Command avrdude -ErrorAction SilentlyContinue
    if ($cmd) { return $cmd.Source }
    $pioHome = if ($env:PLATFORMIO_CORE_DIR) { $env:PLATFORMIO_CORE_DIR } else { Join-Path $env:USERPROFILE ".platformio" }
    $candidate = Join-Path $pioHome "packages\tool-avrdude\bin\avrdude.exe"
    if (Test-Path -LiteralPath $candidate) { return $candidate }
    throw "avrdude not found (install PlatformIO AVR platform or set AVRDUDE)"
}

function Ensure-Sprkc {
    $root = Get-BoardFirmwareRoot
    $outDir = Join-Path $root "obj\tools"
    $out = Join-Path $outDir "sprkc.exe"
    if (-not (Test-Path -LiteralPath $outDir)) {
        New-Item -ItemType Directory -Path $outDir -Force | Out-Null
    }
    $override = $env:SPRKC
    if ($override -and $override -ne $out) {
        if (Test-Path -LiteralPath $override) { return $override }
        $cmd = Get-Command $override -ErrorAction SilentlyContinue
        if ($cmd) { return $cmd.Source }
        throw "SPRKC=$override not found"
    }
    Write-Host "==> go build sprkc -> $out"
    Push-Location $root
    try {
        & go build -o $out ./tools/sprkc/cmd/sprkc
        if ($LASTEXITCODE -ne 0) { throw "go build sprkc failed" }
    } finally {
        Pop-Location
    }
    $env:SPRKC = $out
    return $out
}

function Invoke-Sprkc {
    param(
        [Parameter(ValueFromRemainingArguments = $true)]
        [string[]]$RemainingArgs
    )
    $exe = Ensure-Sprkc
    & $exe @RemainingArgs
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}
