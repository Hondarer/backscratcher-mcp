# Checks download.ps1 Test-EngineRange against engine-range-cases.json, the table that
# engine-range.test.py uses for resolve_extensions.py satisfies. Needs no module (no Pester).
# download.ps1 runs its download when it is dot-sourced, so the function definitions it needs are
# taken from its syntax tree and defined here; the script itself is not run.
# Usage: powershell -NoProfile -File tests\engine-range.test.ps1   (exit code 1 on a failure)

Set-StrictMode -Version 2.0
$ErrorActionPreference = "Stop"

$skill = Split-Path -Parent $PSScriptRoot
$download = Join-Path $skill "scripts\windows\download.ps1"
$parseErrors = $null
$tree = [System.Management.Automation.Language.Parser]::ParseFile($download, [ref]$null, [ref]$parseErrors)
if ($parseErrors -and @($parseErrors).Count -gt 0) {
    throw "cannot parse ${download}: $($parseErrors[0].Message)"
}
$needed = @("Get-VersionPart", "Compare-Version", "Test-EngineRange")
$definitions = $tree.FindAll({ param($n) $n -is [System.Management.Automation.Language.FunctionDefinitionAst] -and $needed -contains $n.Name }, $true)
if (@($definitions).Count -ne $needed.Count) {
    throw "download.ps1 does not define all of: $($needed -join ', ')"
}
foreach ($d in $definitions) {
    . ([scriptblock]::Create($d.Extent.Text))
}

$cases = (Get-Content -Raw -Encoding UTF8 (Join-Path $PSScriptRoot "engine-range-cases.json") | ConvertFrom-Json).cases
if (@($cases).Count -eq 0) {
    Write-Output "FAIL no cases"
    exit 1
}
$fails = 0
foreach ($c in $cases) {
    $got = [bool](Test-EngineRange -Range ([string]$c.range) -Version ([string]$c.version))
    if ($got -eq [bool]$c.want) {
        Write-Output ("ok   Test-EngineRange('{0}', '{1}') = {2}" -f $c.range, $c.version, $got)
    } else {
        Write-Output ("FAIL Test-EngineRange('{0}', '{1}') = {2}, want {3}" -f $c.range, $c.version, $got, $c.want)
        $fails++
    }
}
Write-Output ("{0} cases, {1} failed" -f @($cases).Count, $fails)
if ($fails -gt 0) {
    exit 1
}
