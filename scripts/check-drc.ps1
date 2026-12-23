# KiCad DRC against the combined OSH Park + PCBWay fab rules for every board PCB (tht + variants).
# Rules come from each project's .kicad_pro + .kicad_dru, written by `sboardc fab` (tools/sboardc/fab.kicad_dru).
# Usage: scripts\check-drc.ps1 [board-name...]   (default: all boards)
# Reports: obj\drc\<project>.json. Exit status 1 if any PCB has DRC errors.
# Also checks the solder mask settings stored in each .kicad_pcb (OSH Park: expansion 0.0508 mm, min web 0).
param([Parameter(ValueFromRemainingArguments = $true)][string[]]$Boards)

$Root = Split-Path -Parent $PSScriptRoot
$kicadCli = if ($env:KICAD_CLI) { $env:KICAD_CLI } else { "kicad-cli" }
if (-not (Get-Command $kicadCli -ErrorAction SilentlyContinue)) {
    $fallback = "C:\Program Files\KiCad\10.0\bin\kicad-cli.exe"
    if (Test-Path $fallback) { $kicadCli = $fallback } else {
        Write-Error "kicad-cli not found (install KiCad 10+ or set KICAD_CLI)"; exit 2
    }
}

$out = Join-Path $Root "obj\drc"
New-Item -ItemType Directory -Force $out | Out-Null

$boardDirs = Get-ChildItem (Join-Path $Root "boards") -Directory | ForEach-Object { Get-ChildItem $_.FullName -Directory }
if ($Boards) { $boardDirs = $boardDirs | Where-Object { $Boards -contains $_.Name } }

$fail = 0
foreach ($dir in ($boardDirs | Sort-Object Name)) {
    $pcbs = @(Get-ChildItem $dir.FullName -Filter *.kicad_pcb) + @(Get-ChildItem $dir.FullName -Directory | Where-Object { -not $_.Name.StartsWith(".") } | ForEach-Object { Get-ChildItem $_.FullName -Filter *.kicad_pcb })
    foreach ($pcb in $pcbs) {
        $base = [IO.Path]::GetFileNameWithoutExtension($pcb.Name)
        if (-not (Test-Path ([IO.Path]::ChangeExtension($pcb.FullName, ".kicad_dru")))) {
            Write-Output "FAIL ${base}: no .kicad_dru (run: go run ./tools/sboardc/cmd/sboardc fab)"; $fail = 1; continue
        }
        $report = Join-Path $out "$base.json"
        $log = & $kicadCli pcb drc --severity-error --format json -o $report $pcb.FullName 2>&1 | Out-String
        $errors = if ($log -match 'Found (\d+) violations') { $Matches[1] } else { "?" }
        $unconnected = if ($log -match 'Found (\d+) unconnected items') { $Matches[1] } else { "?" }

        $text = Get-Content $pcb.FullName -Raw
        $mask = if ($text -match '\(pad_to_mask_clearance ([\d.]+)\)') { $Matches[1] } else { "0" }
        $web = if ($text -match '\(solder_mask_min_width ([\d.]+)\)') { $Matches[1] } else { "0" }
        $maskNote = ""
        if ($mask -ne "0.0508") { $maskNote += "  [mask expansion $mask, OSH Park wants 0.0508]" }
        if ($web -ne "0") { $maskNote += "  [mask min web $web, OSH Park wants 0]" }

        if ($errors -eq "0" -and $unconnected -eq "0") { Write-Output "ok   $base$maskNote" }
        else { Write-Output "FAIL ${base}: $errors errors, $unconnected unconnected$maskNote  ($report)"; $fail = 1 }
    }
}
exit $fail
