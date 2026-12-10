# Exercise Merge-BscsNoProxyValue and Add-BscsNoProxyLoopback (the NO_PROXY step of start.ps1) without code-server.
Set-StrictMode -Version 2.0
$ErrorActionPreference = "Stop"
if ([Environment]::OSVersion.Platform -ne [PlatformID]::Win32NT) {
    return
}

. (Join-Path (Split-Path -Parent $PSScriptRoot) "scripts\windows\common.ps1")

function Assert-Equal {
    param([string]$Name, [string]$Expected, [string]$Actual)
    if ($Expected -ne $Actual) {
        throw "${Name}: expected '$Expected', got '$Actual'"
    }
    Write-Output "ok   $Name"
}

$names = @("HTTPS_PROXY", "HTTP_PROXY", "NO_PROXY")
$saved = @{}
foreach ($n in $names) {
    $saved[$n] = [Environment]::GetEnvironmentVariable($n, "Process")
}
try {
    Assert-Equal -Name "no existing value" -Expected "127.0.0.1,localhost,::1" -Actual (Merge-BscsNoProxyValue -Value "")
    Assert-Equal -Name "null value" -Expected "127.0.0.1,localhost,::1" -Actual (Merge-BscsNoProxyValue -Value $null)
    Assert-Equal -Name "appends after existing values" -Expected "example.com,127.0.0.1,localhost,::1" -Actual (Merge-BscsNoProxyValue -Value "example.com")
    Assert-Equal -Name "adds only missing values" -Expected "localhost,10.0.0.1,127.0.0.1,::1" -Actual (Merge-BscsNoProxyValue -Value "localhost,10.0.0.1")
    Assert-Equal -Name "keeps duplicates and adds nothing when all present" -Expected "localhost,localhost, 127.0.0.1,::1,a" -Actual (Merge-BscsNoProxyValue -Value "localhost,localhost, 127.0.0.1,::1,a")
    Assert-Equal -Name "does not match a longer name" -Expected "localhost.localdomain,127.0.0.1,localhost,::1" -Actual (Merge-BscsNoProxyValue -Value "localhost.localdomain")

    foreach ($n in $names) { [Environment]::SetEnvironmentVariable($n, $null, "Process") }
    Add-BscsNoProxyLoopback
    Assert-Equal -Name "no proxy leaves NO_PROXY unset" -Expected "" -Actual ([string][Environment]::GetEnvironmentVariable("NO_PROXY", "Process"))
    $env:NO_PROXY = "a"
    Add-BscsNoProxyLoopback
    Assert-Equal -Name "no proxy leaves an existing value" -Expected "a" -Actual $env:NO_PROXY
    $env:HTTPS_PROXY = "http://127.0.0.1:1"
    Add-BscsNoProxyLoopback
    Assert-Equal -Name "HTTPS_PROXY adds the loopback entries" -Expected "a,127.0.0.1,localhost,::1" -Actual $env:NO_PROXY
    $env:HTTPS_PROXY = $null
    $env:NO_PROXY = $null
    $env:HTTP_PROXY = "http://127.0.0.1:1"
    Add-BscsNoProxyLoopback
    Assert-Equal -Name "HTTP_PROXY alone counts" -Expected "127.0.0.1,localhost,::1" -Actual $env:NO_PROXY
}
finally {
    foreach ($n in $names) { [Environment]::SetEnvironmentVariable($n, $saved[$n], "Process") }
}
