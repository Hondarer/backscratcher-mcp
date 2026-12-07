# Exercise the installer's configuration step without code-server or Pester.
Set-StrictMode -Version 2.0
$ErrorActionPreference = "Stop"
if ([Environment]::OSVersion.Platform -ne [PlatformID]::Win32NT) {
    return
}

. (Join-Path (Split-Path -Parent $PSScriptRoot) "scripts\windows\common.ps1")

function Assert-PrivateConfig {
    param([string]$Path)
    $acl = Get-Acl -LiteralPath $Path
    $rules = $acl.GetAccessRules($true, $true, [System.Security.Principal.SecurityIdentifier])
    $userSid = [System.Security.Principal.WindowsIdentity]::GetCurrent().User
    if (-not $acl.AreAccessRulesProtected -or $rules.Count -ne 1) {
        throw "expected disabled inheritance and exactly one access rule"
    }
    $rule = $rules[0]
    if ($rule.IsInherited -or -not $rule.IdentityReference.Equals($userSid) -or
        $rule.AccessControlType -ne 'Allow' -or $rule.FileSystemRights -ne 'FullControl') {
        throw "expected an explicit Allow FullControl rule for the current user"
    }
}

$temp = Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString("n"))
New-Item -ItemType Directory -Path $temp | Out-Null
try {
    $config = @{ ConfigFile = Join-Path $temp "config.yaml"; PortFirst = 8080 }
    Initialize-BscsConfigFile -Config $config
    Assert-PrivateConfig -Path $config.ConfigFile

    Remove-Item -LiteralPath $config.ConfigFile
    [IO.File]::WriteAllText($config.ConfigFile, "# existing configuration")
    if ((Get-Acl -LiteralPath $config.ConfigFile).AreAccessRulesProtected) {
        throw "expected the existing file to start with inheritance enabled"
    }
    $hash = (Get-FileHash -LiteralPath $config.ConfigFile).Hash
    $message = Initialize-BscsConfigFile -Config $config
    if ($message -ne "keeping the existing configuration: $($config.ConfigFile)") {
        throw "missing existing configuration message"
    }
    Assert-PrivateConfig -Path $config.ConfigFile
    if ((Get-FileHash -LiteralPath $config.ConfigFile).Hash -ne $hash) {
        throw "existing configuration contents changed"
    }
    Write-Output "ok   new and existing configuration file ACLs"
}
finally {
    Remove-Item -LiteralPath $temp -Recurse -Force
}
