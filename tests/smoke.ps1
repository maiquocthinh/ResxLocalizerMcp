#!/usr/bin/env pwsh
# Smoke test: directly run the compiled binary (no go test).
param(
    [Parameter(Mandatory=$true)]
    [string]$Binary
)

$ErrorActionPreference = "Stop"
$tmp = if ($env:TEMP) { $env:TEMP } elseif ($env:TMPDIR) { $env:TMPDIR } else { "/tmp" }
$Workspace = Join-Path $tmp "resxlocalizer-smoke-$(Get-Random)"
New-Item -ItemType Directory -Path $Workspace -Force | Out-Null
$cleanup = { Remove-Item -Recurse -LiteralPath $Workspace -ErrorAction SilentlyContinue }
Register-EngineEvent -SourceIdentifier PowerShell.Exiting -Action $cleanup | Out-Null

Copy-Item (Join-Path $PSScriptRoot "testdata/sample.resx") (Join-Path $Workspace "sample.resx")
Copy-Item (Join-Path $PSScriptRoot "testdata/sample.designer.cs") (Join-Path $Workspace "sample.designer.cs")

function Send-Receive {
    param($Id, $Body)
    $req = @{jsonrpc="2.0"; id=$Id} + $Body | ConvertTo-Json -Compress -Depth 10
    $stdin.WriteLine($req)
    $stdin.Flush()
    $line = $stdout.ReadLine()
    if (-not $line) { throw "no response for request $Id" }
    $resp = $line | ConvertFrom-Json
    if ($resp.error) { throw "error: $($resp.error.message)" }
    return $resp
}

try {
    $psi = New-Object System.Diagnostics.ProcessStartInfo
    $psi.FileName = $Binary
    $psi.RedirectStandardInput = $true
    $psi.RedirectStandardOutput = $true
    $psi.RedirectStandardError = $true
    $psi.UseShellExecute = $false
    $psi.CreateNoWindow = $true
    $psi.WorkingDirectory = $Workspace
    $proc = [System.Diagnostics.Process]::Start($psi)
    $stdin = $proc.StandardInput
    $stdout = $proc.StandardOutput

    # Initialize
    $r = Send-Receive -Id 1 -Body @{method="initialize";params=@{protocolVersion="2024-11-05";capabilities=@{};clientInfo=@{name="smoke";version="1"}}}
    if ($r.id -ne 1) { throw "initialize: expected id 1" }
    Write-Host "PASS initialize"

    # tools/list
    $r = Send-Receive -Id 2 -Body @{method="tools/list"}
    $tools = ($r.result.tools | ForEach-Object { $_.name }) -join ","
    if ($tools -notmatch "resx_find_by_value") { throw "missing find_by_value" }
    Write-Host "PASS tools/list [$tools]"

    # find_by_value
    $r = Send-Receive -Id 3 -Body @{method="tools/call";params=@{name="resx_find_by_value";arguments=@{resxFilePaths=@((Join-Path $Workspace "sample.resx"));query="Goodbye";ignoreCase=$false;normalizeWhitespace=$false}}}
    if ($r.result.content[0].text -notmatch "Farewell") { throw "find_by_value: expected Farewell" }
    Write-Host "PASS find_by_value"

    # allocate_keys
    $r = Send-Receive -Id 4 -Body @{method="tools/call";params=@{name="resx_allocate_keys";arguments=@{resxFilePath=(Join-Path $Workspace "sample.resx");startKey="TrL-1000";values=@("First","Second","Third");prefix="TrL-"}}}
    if ($r.result.content[0].text -notmatch "TrL-1002") { throw "allocate_keys: missing TrL-1002" }
    Write-Host "PASS allocate_keys"

    # upsert
    $r = Send-Receive -Id 5 -Body @{method="tools/call";params=@{name="resx_upsert_entries_preserve_format";arguments=@{resxFilePath=(Join-Path $Workspace "sample.resx");entries=@(@{name="SmokeKey";value="Smoke Value";comment="Smoke test"});dryRun=$false;createBackup=$false}}}
    if ($r.result.content[0].text -notmatch "insertedKeys") { throw "upsert: missing insertedKeys" }
    $content = Get-Content (Join-Path $Workspace "sample.resx") -Raw
    if ($content -notmatch "SmokeKey") { throw "upsert: SmokeKey not in file" }
    Write-Host "PASS upsert"

    # regenerate designer (dry-run)
    $r = Send-Receive -Id 6 -Body @{method="tools/call";params=@{name="resx_regenerate_designer";arguments=@{resxFilePath=(Join-Path $Workspace "sample.resx");designerFilePath=(Join-Path $Workspace "sample.designer.cs");newlineMode="lf";bomMode="withoutBom";publicClass=$false;dryRun=$true;createBackup=$false}}}
    if ($r.result.content[0].text -notmatch '"changed":true') { throw "regenerate dry-run: expected changed" }
    Write-Host "PASS regenerate_designer (dry-run)"

    # regenerate designer (real)
    $r = Send-Receive -Id 7 -Body @{method="tools/call";params=@{name="resx_regenerate_designer";arguments=@{resxFilePath=(Join-Path $Workspace "sample.resx");designerFilePath=(Join-Path $Workspace "sample.designer.cs");newlineMode="lf";bomMode="withoutBom";publicClass=$false;dryRun=$false;createBackup=$true}}}
    if ($r.result.content[0].text -notmatch '"changed":true') { throw "regenerate: expected changed" }
    $designer = Get-Content (Join-Path $Workspace "sample.designer.cs") -Raw
    if ($designer -notmatch "SmokeKey") { throw "regenerate: SmokeKey not in designer" }
    if (-not (Test-Path (Join-Path $Workspace "sample.designer.cs.bak"))) { throw "regenerate: backup not created" }
    Write-Host "PASS regenerate_designer (real)"

    # Shutdown
    $stdin.WriteLine('{"jsonrpc":"2.0","method":"shutdown"}')
    $stdin.Close()
    $proc.WaitForExit(3000) | Out-Null

    Write-Host "`nALL TESTS PASSED"
    exit 0
} catch {
    Write-Host "FAIL: $_"
    exit 1
} finally {
    if ($proc -and !$proc.HasExited) { $proc.Kill() }
    Remove-Item -Recurse -LiteralPath $Workspace -Force -ErrorAction SilentlyContinue
}
