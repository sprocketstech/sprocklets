# Export STEP assemblies from KiCad PCBs → bin/<board>/<board>-{tht,0805}.step
param(
    [Parameter(Mandatory = $true, Position = 0)]
    [string]$Board
)

$ErrorActionPreference = "Stop"
. "$PSScriptRoot\lib\board-hardware.ps1"

$Root = Get-BoardHardwareRoot
$KicadCli = if ($env:KICAD_CLI) { $env:KICAD_CLI } else { "kicad-cli" }

$kicadCmd = Get-Command $KicadCli -ErrorAction SilentlyContinue
if (-not $kicadCmd -and -not (Test-Path -LiteralPath $KicadCli)) {
    Write-Error "$KicadCli not found (install KiCad 10+)"
}

$Sboard = Find-BoardSboard -Root $Root -Board $Board
if (-not $Sboard) {
    Write-Error "board not found: $Board"
}

$BoardDir = Split-Path -Parent $Sboard
$BinDir = Get-BoardBinDir -Board $Board
New-Item -ItemType Directory -Path $BinDir -Force | Out-Null
Remove-LegacyStepFiles -BinDir $BinDir -Board $Board
Remove-LegacyBomFiles -BinDir $BinDir -Board $Board

$exported = 0
foreach ($build in (Get-BoardBuilds -Sboard $Sboard)) {
    $pcb = Get-BoardPcbPath -BoardDir $BoardDir -Board $Board -Build $build
    $out = Get-BoardStepPath -BinDir $BinDir -Board $Board -Build $build
    if ($build -ne "tht" -and $build -notlike "smt_*") {
        Write-Host "==> $build shares the tht PCB (fitted parts differ); no separate STEP"
        continue
    }
    if (-not (Test-Path -LiteralPath $pcb)) {
        Write-Warning "skip $build (missing $pcb)"
        continue
    }
    Write-Host "==> $KicadCli pcb export step ($build)"
    Write-Host "    $pcb -> $out"
    # kicad-cli prints warnings on stderr; don't treat those as terminating errors.
    $prevEap = $ErrorActionPreference
    $ErrorActionPreference = "Continue"
    try {
        & $KicadCli pcb export step `
            -o $out `
            --subst-models `
            --no-dnp `
            -f `
            $pcb
        $code = $LASTEXITCODE
    } finally {
        $ErrorActionPreference = $prevEap
    }
    if ($code -ne 0) { exit $code }
    $exported++
}

if ($exported -eq 0) {
    Write-Error "no STEP files exported for $Board"
}

Write-Host "==> exported $exported STEP file(s) to $BinDir\"
