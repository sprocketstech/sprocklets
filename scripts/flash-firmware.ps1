# Flash cog firmware from bin/<board>/ using avrdude (fuses + hex).
param(
    [Parameter(Mandatory = $true, Position = 0)]
    [string]$Board,

    [switch]$SkipFuses
)

$ErrorActionPreference = "Stop"
. "$PSScriptRoot\lib\board-firmware.ps1"

$Manifest = Get-FirmwareManifestPath -Board $Board
$Hex = Get-FirmwareHexPath -Board $Board

if (-not (Test-Path -LiteralPath $Manifest)) {
    throw "missing $Manifest (run scripts/build-firmware $Board first)"
}
if (-not (Test-Path -LiteralPath $Hex)) {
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

$avrArgs = @("-c", $Programmer, "-p", $Part)
if ($Port) { $avrArgs += @("-P", $Port) }

Write-Host "==> avrdude: $($avrArgs -join ' ')"
Write-Host "    hex: $Hex"

if (-not $SkipFuses) {
    Write-Host "==> programming fuses (lfuse=$Lfuse hfuse=$Hfuse efuse=$Efuse)"
    & $AvrDude @avrArgs `
        "-U" "lfuse:w:${Lfuse}:m" `
        "-U" "hfuse:w:${Hfuse}:m" `
        "-U" "efuse:w:${Efuse}:m"
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}

Write-Host "==> flashing firmware"
& $AvrDude @avrArgs "-U" "flash:w:${Hex}:i"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "==> done"
