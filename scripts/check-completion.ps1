# Loads the PowerShell completion of backscratcher and checks its candidates.
# usage: check-completion.ps1 BACKSCRATCHER
# Prints one "ok   completion ..." line per check and exits with 1 when a check fails.
param([Parameter(Mandatory = $true)][string]$Binary)
$ErrorActionPreference = 'Stop'

$work = Join-Path ([IO.Path]::GetTempPath()) ('bsc' + [guid]::NewGuid().ToString('N').Substring(0, 8))
$bin = Join-Path $work 'bin'
New-Item -ItemType Directory -Force $bin | Out-Null
$name = if ($IsWindows -or $env:OS -eq 'Windows_NT') { 'backscratcher.exe' } else { 'backscratcher' }
Copy-Item $Binary (Join-Path $bin $name)
$env:PATH = $bin + [IO.Path]::PathSeparator + $env:PATH
# No session runs there, so the tools come from the built-in list.
$env:BACKSCRATCHER_SESSION_DIR = Join-Path $work 's'
$env:BACKSCRATCHER_SESSION = ''

$failed = 0
try {
    "PowerShell $($PSVersionTable.PSVersion)"
    Invoke-Expression ((& backscratcher completion powershell) -join "`n")

    function Get-Candidate([string]$Line) {
        $r = TabExpansion2 -inputScript $Line -cursorColumn $Line.Length
        @($r.CompletionMatches | ForEach-Object { $_.CompletionText }) -join ' '
    }
    function Test-Candidate([string]$Line, [string]$Expected) {
        $got = Get-Candidate $Line
        if ($got -eq $Expected) {
            "ok   completion powershell: '$Line' -> $got"
        } else {
            "FAIL completion powershell: '$Line' -> '$got', expected '$Expected'"
            $script:failed++
        }
    }
    Test-Candidate 'backscratcher se' 'session'
    Test-Candidate 'backscratcher session st' 'start status stop'
    Test-Candidate 'backscratcher session start --det' '--detach'
    Test-Candidate 'backscratcher call fs_re' 'fs_read fs_remove'
    Test-Candidate 'backscratcher call fs_read pa' 'path='
    Test-Candidate 'backscratcher call fs_read --pr' '--pretty'
    Test-Candidate 'backscratcher tools sys_get_i' 'sys_get_info'
    Test-Candidate 'backscratcher.exe call fs_re' 'fs_read fs_remove'
} finally {
    Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue
}
if ($failed -gt 0) { exit 1 }
