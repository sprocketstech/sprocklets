# Codegen + build cog firmware: sprkc → PlatformIO (obj/) → bin/
param(
    [Parameter(Mandatory = $true, Position = 0)]
    [string]$Board,

    [Parameter(Position = 1)]
    [string]$Target = ""
)

$ErrorActionPreference = "Stop"
. "$PSScriptRoot\lib\board-firmware.ps1"

$Root = Get-BoardFirmwareRoot
$EnvName = if ($env:PIO_ENV) { $env:PIO_ENV } else { "attiny85" }
$Pio = if ($env:PIO) { $env:PIO } else { "pio" }

$Project = Find-FirmwareProject -Root $Root -Board $Board
if (-not $Project) {
    Write-Error "firmware project not found for board $Board`n  expected boards/*/$Board/firmware/"
}

$ObjDir = Get-FirmwareObjDir -Board $Board
$BinDir = Get-FirmwareBinDir -Board $Board
New-Item -ItemType Directory -Path $ObjDir -Force | Out-Null
New-Item -ItemType Directory -Path $BinDir -Force | Out-Null

Write-Host "==> sprkc build $Project"
Invoke-Sprkc build $Project

Push-Location $Project
try {
    if ($Target) {
        Write-Host "==> pio run -e $EnvName --target $Target (obj: $ObjDir)"
        & $Pio run -e $EnvName --target $Target
    } else {
        Write-Host "==> pio run -e $EnvName (obj: $ObjDir)"
        & $Pio run -e $EnvName
    }
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} finally {
    Pop-Location
}

Write-FirmwareManifest -Board $Board -ProjectDir $Project -EnvName $EnvName
Copy-FirmwareArtifacts -Board $Board -ObjDir $ObjDir -EnvName $EnvName

Write-Host "==> done: $Project"
Write-Host "    obj:  $ObjDir\"
Write-Host "    bin:  $BinDir\firmware.hex"
$json = Join-Path $BinDir "$Board.json"
if (Test-Path -LiteralPath $json) {
    Write-Host "    sprk: $json"
}
