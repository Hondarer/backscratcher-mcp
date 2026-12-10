# Exercise Merge-BscsNoProxyValue and Set-BscsNoProxy (the NO_PROXY step of start.ps1) without code-server.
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
    Assert-Equal "no existing value" "127.0.0.1,localhost,::1" (Merge-BscsNoProxyValue -Value "")
    Assert-Equal "null value" "127.0.0.1,localhost,::1" (Merge-BscsNoProxyValue -Value $null)
    Assert-Equal "appends after existing values" "example.com,127.0.0.1,localhost,::1" (Merge-BscsNoProxyValue -Value "example.com")
    Assert-Equal "adds only missing values" "localhost,10.0.0.1,127.0.0.1,::1" (Merge-BscsNoProxyValue -Value "localhost,10.0.0.1")
    Assert-Equal "keeps duplicates and adds nothing when all present" "localhost,localhost, 127.0.0.1,::1,a" (Merge-BscsNoProxyValue -Value "localhost,localhost, 127.0.0.1,::1,a")
    Assert-Equal "does not match a longer name" "localhost.localdomain,127.0.0.1,localhost,::1" (Merge-BscsNoProxyValue -Value "localhost.localdomain")

    foreach ($n in $names) { [Environment]::SetEnvironmentVariable($n, $null, "Process") }
    Set-BscsNoProxy
    Assert-Equal "no proxy leaves NO_PROXY unset" "" ([string][Environment]::GetEnvironmentVariable("NO_PROXY", "Process"))
    $env:NO_PROXY = "a"
    Set-BscsNoProxy
    Assert-Equal "no proxy leaves an existing value" "a" $env:NO_PROXY
    $env:HTTPS_PROXY = "http://127.0.0.1:1"
    Set-BscsNoProxy
    Assert-Equal "HTTPS_PROXY adds the loopback entries" "a,127.0.0.1,localhost,::1" $env:NO_PROXY
    $env:HTTPS_PROXY = $null
    $env:NO_PROXY = $null
    $env:HTTP_PROXY = "http://127.0.0.1:1"
    Set-BscsNoProxy
    Assert-Equal "HTTP_PROXY alone counts" "127.0.0.1,localhost,::1" $env:NO_PROXY
}
finally {
    foreach ($n in $names) { [Environment]::SetEnvironmentVariable($n, $saved[$n], "Process") }
}
