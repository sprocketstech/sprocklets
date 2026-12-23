# Build board hardware: sboardc → KiCad projects + bin/<board>/{tht,0805} BOM
param(
    [Parameter(Mandatory = $true, Position = 0)]
    [string]$Board
)

$ErrorActionPreference = "Stop"
. "$PSScriptRoot\lib\board-hardware.ps1"

$Root = Get-BoardHardwareRoot
$SboardSrc = Find-BoardSboard -Root $Root -Board $Board
if (-not $SboardSrc) {
    Write-Error "board source not found: $Board (searched boards/{cogs,controllers,power,structure}/)"
}

Write-Host "==> sboardc build $Board"
Invoke-Sboardc build $SboardSrc

$kicadCli = if ($env:KICAD_CLI) { $env:KICAD_CLI } else { "kicad-cli" }
$kicadCmd = Get-Command $kicadCli -ErrorAction SilentlyContinue
if ($kicadCmd -or (Test-Path -LiteralPath $kicadCli)) {
    Write-Host "==> export STEP"
    & "$PSScriptRoot\export-step.ps1" $Board
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} else {
    Write-Warning "kicad-cli not found; skipping STEP export"
}

Write-Host "==> done (hardware)"
$BoardDir = Split-Path -Parent $SboardSrc
$BinDir = Join-Path $Root "bin\$Board"
Get-ChildItem -LiteralPath $BoardDir -Recurse -Filter "*.kicad_pro" -ErrorAction SilentlyContinue | ForEach-Object {
    $rel = $_.FullName.Substring($BoardDir.Length).TrimStart('\', '/')
    Write-Host "    $rel  (+ matching .kicad_sch / .kicad_pcb)"
}
if (Test-Path -LiteralPath $BinDir) {
    Write-Host "    bin/$Board/  ($Board-{tht,0805}.{step,bom.xlsx})"
}
