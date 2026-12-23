# Import legacy KiCad projects into new board directories, then build.
param(
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$Boards
)

$ErrorActionPreference = "Stop"
. "$PSScriptRoot\lib\board-hardware.ps1"

$Root = Get-BoardHardwareRoot
$LegacyRoot = if ($env:LEGACY_ROOT) { $env:LEGACY_ROOT } else { Join-Path $Root "..\old\sprocklets" }

if (-not $Boards -or $Boards.Count -eq 0) {
    $Boards = @(
        "P-USB-CP", "P-PGM-FT", "C-ESP-12",
        "S-SPC-01", "S-CRN-01", "S-CRN-02", "S-TRM-01", "S-TRM-02"
    )
}

Write-Host "==> migrate from $LegacyRoot"
Invoke-Sboardc migrate --legacy $LegacyRoot @Boards

foreach ($board in $Boards) {
    Write-Host "==> build $board"
    try {
        & "$PSScriptRoot\build-hardware.ps1" $board
        if ($LASTEXITCODE -ne 0) {
            Write-Warning "build failed for $board (schematic/PCB may need manual fixes)"
        }
    } catch {
        Write-Warning "build failed for $board (schematic/PCB may need manual fixes)"
    }
}

Write-Host "==> done"
