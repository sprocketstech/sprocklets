# Shared helpers for board hardware build/export scripts.
$script:BoardHardwareLibDir = Split-Path -Parent $MyInvocation.MyCommand.Path

function Get-BoardHardwareRoot {
    $root = Split-Path -Parent (Split-Path -Parent $script:BoardHardwareLibDir)
    return (Resolve-Path $root).Path
}

function Find-BoardSboard {
    param(
        [string]$Root,
        [string]$Board
    )
    foreach ($sub in @("cogs", "controllers", "power", "structure")) {
        $candidate = Join-Path $Root "boards\$sub\$Board\$Board.sboard"
        if (Test-Path -LiteralPath $candidate) {
            return $candidate
        }
    }
    return $null
}

function Get-AllBoards {
    param([string]$Root)
    $names = [System.Collections.Generic.HashSet[string]]::new()
    foreach ($sub in @("cogs", "controllers", "power", "structure")) {
        $dir = Join-Path $Root "boards\$sub"
        if (-not (Test-Path -LiteralPath $dir)) { continue }
        Get-ChildItem -LiteralPath $dir -Directory | ForEach-Object {
            $name = $_.Name
            $sboard = Join-Path $_.FullName "$name.sboard"
            if (Test-Path -LiteralPath $sboard) {
                [void]$names.Add($name)
            }
        }
    }
    return ($names | Sort-Object)
}

function Test-BoardHasSchematic {
    param(
        [string]$Root,
        [string]$Board
    )
    $sboard = Find-BoardSboard -Root $Root -Board $Board
    if (-not $sboard) { return $false }
    $sch = Join-Path (Split-Path -Parent $sboard) "$Board.kicad_sch"
    return (Test-Path -LiteralPath $sch)
}

function Ensure-Sboardc {
    $root = Get-BoardHardwareRoot
    $outDir = Join-Path $root "obj\tools"
    $out = Join-Path $outDir "sboardc.exe"
    if (-not (Test-Path -LiteralPath $outDir)) {
        New-Item -ItemType Directory -Path $outDir -Force | Out-Null
    }
    # Always rebuild local binary so script runs pick up Go changes.
    # SBARDC overrides only when set to a path other than the local build output.
    $override = $env:SBARDC
    if ($override -and $override -ne $out) {
        if (Test-Path -LiteralPath $override) { return $override }
        $cmd = Get-Command $override -ErrorAction SilentlyContinue
        if ($cmd) { return $cmd.Source }
        throw "SBARDC=$override not found"
    }
    Write-Host "==> go build sboardc -> $out"
    Push-Location $root
    try {
        & go build -o $out ./tools/sboardc/cmd/sboardc
        if ($LASTEXITCODE -ne 0) { throw "go build sboardc failed" }
    } finally {
        Pop-Location
    }
    $env:SBARDC = $out
    return $out
}

function Invoke-Sboardc {
    param(
        [Parameter(ValueFromRemainingArguments = $true)]
        [string[]]$RemainingArgs
    )
    $exe = Ensure-Sboardc
    & $exe @RemainingArgs
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}

function Get-BoardBinDir {
    param([string]$Board)
    return (Join-Path (Get-BoardHardwareRoot) "bin\$Board")
}

function Get-VariantBinSuffix {
    param([string]$Build)
    switch ($Build) {
        "tht" { return "tht" }
        "smt_0805" { return "0805" }
        "smt_0402" { return "0402" }
        default {
            if ($Build -like "smt_*") { return $Build.Substring(4) }
            return $Build
        }
    }
}

function Get-BoardPcbPath {
    param(
        [string]$BoardDir,
        [string]$Board,
        [string]$Build
    )
    if ($Build -eq "tht") {
        return (Join-Path $BoardDir "$Board.kicad_pcb")
    }
    return (Join-Path $BoardDir "$Build\$Board-$Build.kicad_pcb")
}

function Get-BoardStepPath {
    param(
        [string]$BinDir,
        [string]$Board,
        [string]$Build
    )
    $suffix = Get-VariantBinSuffix -Build $Build
    return (Join-Path $BinDir "$Board-$suffix.step")
}

function Get-BoardBuilds {
    param([string]$Sboard)
    $builds = @()
    foreach ($line in Get-Content -LiteralPath $Sboard) {
        if ($line -match '^\s*build\s+(\S+)') {
            $builds += $Matches[1]
        }
    }
    return $builds
}

function Remove-LegacyBomFiles {
    param(
        [string]$BinDir,
        [string]$Board
    )
    $legacy = Join-Path $BinDir "$Board.bom.xlsx"
    if (Test-Path -LiteralPath $legacy) { Remove-Item -LiteralPath $legacy -Force }
    foreach ($sub in @("tht", "0805", "0402", "smt_0805", "smt_0402")) {
        $p1 = Join-Path $BinDir "$sub\$Board.bom.xlsx"
        $p2 = Join-Path $BinDir "$sub\$Board-$sub.bom.xlsx"
        if (Test-Path -LiteralPath $p1) { Remove-Item -LiteralPath $p1 -Force }
        if (Test-Path -LiteralPath $p2) { Remove-Item -LiteralPath $p2 -Force }
    }
}

function Remove-LegacyStepFiles {
    param(
        [string]$BinDir,
        [string]$Board
    )
    foreach ($rel in @(
        "$Board.step",
        "tht\$Board.step",
        "0805\$Board.step",
        "0402\$Board.step"
    )) {
        $p = Join-Path $BinDir $rel
        if (Test-Path -LiteralPath $p) { Remove-Item -LiteralPath $p -Force }
    }
}
