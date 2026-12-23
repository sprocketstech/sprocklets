# Generate host SDK headers from .sprk definitions, and copy them into ../esphome-sprocklets if it is there
param(
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$RemainingArgs
)

$ErrorActionPreference = "Stop"
. "$PSScriptRoot\lib\board-firmware.ps1"

Invoke-Sprkc sdk @RemainingArgs

$EsphomeDir = Join-Path $PSScriptRoot "..\..\esphome-sprocklets"
if (-not $RemainingArgs -and (Test-Path $EsphomeDir)) {
    Invoke-Sprkc sync-host $EsphomeDir
}
