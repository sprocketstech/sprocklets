# Build hardware + firmware for a Sprocklet board
param(
    [Parameter(Mandatory = $true, Position = 0)]
    [string]$Board,

    [Parameter(Position = 1)]
    [string]$PioTarget = ""
)

$ErrorActionPreference = "Stop"

& "$PSScriptRoot\build-hardware.ps1" $Board
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

if ($PioTarget) {
    & "$PSScriptRoot\build-firmware.ps1" $Board $PioTarget
} else {
    & "$PSScriptRoot\build-firmware.ps1" $Board
}
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
