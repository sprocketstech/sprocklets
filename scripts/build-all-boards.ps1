# Build hardware (+ firmware when present) for every board under boards/.
param(
    [switch]$HardwareOnly,
    [switch]$FailFast,
    [string]$PioTarget = "",
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$Boards
)

$ErrorActionPreference = "Stop"
. "$PSScriptRoot\lib\board-hardware.ps1"
. "$PSScriptRoot\lib\board-firmware.ps1"

$Root = Get-BoardHardwareRoot

if (-not $Boards -or $Boards.Count -eq 0) {
    $Boards = @(Get-AllBoards -Root $Root)
}

if (-not $Boards -or $Boards.Count -eq 0) {
    Write-Error "no boards found under boards/"
}

[void](Ensure-Sboardc)

Push-Location $Root
try {
    $built = New-Object System.Collections.Generic.List[string]
    $skipped = New-Object System.Collections.Generic.List[string]
    $failed = New-Object System.Collections.Generic.List[string]

    foreach ($board in $Boards) {
        if (-not (Test-BoardHasSchematic -Root $Root -Board $board)) {
            Write-Host "==> skip $board (no $board.kicad_sch)"
            $skipped.Add($board) | Out-Null
            continue
        }

        Write-Host "==> build $board"
        & "$PSScriptRoot\build-hardware.ps1" $board
        if ($LASTEXITCODE -ne 0) {
            $failed.Add($board) | Out-Null
            if ($FailFast) { break }
            continue
        }

        if (-not $HardwareOnly) {
            $project = Find-FirmwareProject -Root $Root -Board $board
            if ($project -and (Test-Path -LiteralPath (Join-Path $project "platformio.ini"))) {
                if ($PioTarget) {
                    & "$PSScriptRoot\build-firmware.ps1" $board $PioTarget
                } else {
                    & "$PSScriptRoot\build-firmware.ps1" $board
                }
                if ($LASTEXITCODE -ne 0) {
                    $failed.Add($board) | Out-Null
                    if ($FailFast) { break }
                    continue
                }
            }
        }

        $built.Add($board) | Out-Null
    }

    Write-Host ""
    Write-Host "==> summary"
    $builtText = if ($built.Count -gt 0) { ($built -join " ") } else { "none" }
    $skippedText = if ($skipped.Count -gt 0) { ($skipped -join " ") } else { "none" }
    $failedText = if ($failed.Count -gt 0) { ($failed -join " ") } else { "none" }
    Write-Host "    built:   $builtText"
    Write-Host "    skipped: $skippedText"
    Write-Host "    failed:  $failedText"

    if ($failed.Count -gt 0) { exit 1 }
} finally {
    Pop-Location
}
