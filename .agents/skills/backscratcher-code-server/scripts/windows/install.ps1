# Install code-server from the kit on this (target) machine, create its configuration, and on the
# first install inject the default settings and extensions. It never connects to the network:
# the release archive and extensions come from packages\ in the kit (see download.ps1 or download.sh).
# Usage: install.ps1 [-Extension FILE.vsix|ID] [-Locale LOCALE] [-Prune]
# -Locale sets the display language (for example ja); without it the existing setting is kept,
# and a new installation starts in English.
# -Prune also deletes the installations (and release archives) of other versions once this one
# is installed; without it they stay. After a successful install the release archive of this
# version is deleted from packages\ because it is no longer needed.

[CmdletBinding()]
param(
    [string]$Extension,
    [string]$Locale,
    [switch]$Prune
)

Set-StrictMode -Version 2.0
$ErrorActionPreference = "Stop"
. (Join-Path $PSScriptRoot "common.ps1")

Assert-BscsWindowsAmd64
$config = Get-BscsConfig
$type = "windows-amd64"

if ($Prune -and @(Get-BscsRunningId -Config $config).Count -gt 0) {
    throw "code-server is running; stop it before -Prune"
}

if (Test-BscsInstalled -Config $config) {
    Write-Output "code-server $($config.Version) is already installed: $($config.InstallDir)"
}
else {
    $archive = Join-Path $config.PackagesDir (Get-BscsAssetName -Config $config -Type $type)
    if (-not (Test-Path -LiteralPath $archive -PathType Leaf)) {
        throw "release archive not found: $archive (run download for $type on the client and send the kit)"
    }
    if (-not (Test-BscsFileHash -Path $archive -Sha256 $config.Sha256[$type])) {
        throw "SHA-256 mismatch: $archive"
    }
    if (@(Get-BscsRunningId -Config $config).Count -gt 0) {
        throw "code-server is running; stop it before reinstalling"
    }
    New-Item -ItemType Directory -Force -Path $config.BaseDir | Out-Null
    # Check the space before extracting, so a full disk fails early instead of leaving a partial tree.
    $free = $null
    try {
        $free = (New-Object System.IO.DriveInfo ([System.IO.Path]::GetPathRoot($config.BaseDir))).AvailableFreeSpace
    }
    catch {
        # DriveInfo does not support UNC paths; skip the check there.
        $free = $null
    }
    if ($null -ne $free -and $free -lt ($config.InstallMiB * 1MB)) {
        throw "not enough disk space for $($config.BaseDir): $($config.InstallMiB) MiB needed, $([int64]($free / 1MB)) MiB available"
    }
    $temp = Join-Path $config.BaseDir (".extract-" + [guid]::NewGuid().ToString("n"))
    New-Item -ItemType Directory -Force -Path $temp | Out-Null
    try {
        # The OS tar.exe, as GNU tar from Git for Windows on PATH cannot handle paths with C:\.
        & (Join-Path $env:SystemRoot "System32\tar.exe") -xzf $archive -C $temp
        if ($LASTEXITCODE -ne 0) {
            throw "failed to extract $archive (tar exit $LASTEXITCODE)"
        }
        $extracted = Join-Path $temp ("code-server-" + $config.Version + "-" + $type)
        if (-not (Test-Path -LiteralPath $extracted)) {
            throw "unexpected archive layout: $archive"
        }
        if (Test-Path -LiteralPath $config.InstallDir) {
            Remove-Item -LiteralPath $config.InstallDir -Recurse -Force
        }
        Move-Item -LiteralPath $extracted -Destination $config.InstallDir
    }
    finally {
        if (Test-Path -LiteralPath $temp) {
            Remove-Item -LiteralPath $temp -Recurse -Force
        }
    }
    Write-Output "installed code-server $($config.Version) ($type): $($config.InstallDir)"
}

foreach ($dir in @($config.UserDataDir, $config.ExtensionsDir, $config.ConfigDir)) {
    New-Item -ItemType Directory -Force -Path $dir | Out-Null
}
if (Test-Path -LiteralPath $config.ConfigFile) {
    Write-Output "keeping the existing configuration: $($config.ConfigFile)"
}
else {
    # The password is never printed: tool output stays in the agent's conversation. The agent copies
    # the configuration to the client with transfer_pull instead.
    $content = @(
        "bind-addr: 127.0.0.1:$($config.PortFirst)"
        "auth: password"
        "password: $(Get-BscsRandomPassword)"
        "cert: false"
        "disable-telemetry: true"
        "disable-update-check: true"
    ) -join "`r`n"
    Write-BscsTextFile -Path $config.ConfigFile -Content ($content + "`r`n")
    Protect-BscsFile -Path $config.ConfigFile
    Write-Output "created the configuration with a new password: $($config.ConfigFile)"
}

# Default settings are placed only where no file exists, so changes made in code-server survive.
foreach ($file in @("User\settings.json", "Machine\settings.json")) {
    $target = Join-Path $config.UserDataDir $file
    if (Test-Path -LiteralPath $target) {
        Write-Output "keeping existing $file"
    }
    else {
        New-Item -ItemType Directory -Force -Path (Split-Path -Parent $target) | Out-Null
        Copy-Item -LiteralPath (Join-Path $config.DefaultsDir $file) -Destination $target
        Write-Output "installed default $file"
    }
}

# Each default extension is installed once. The marker records the IDs applied so far, one per
# line: an extension in it is not installed again, so one the user removed stays removed, and
# extensions that download skipped ("# skipped" lines) are not recorded, so a later kit with them
# installs them. An empty marker records nothing.
$dir = Join-Path $config.PackagesDir "extensions\$type"
$list = Join-Path $dir "resolved-extensions.txt"
if (-not (Test-Path -LiteralPath $list -PathType Leaf)) {
    throw "extension list not found: $list (run download for $type on the client and send the kit)"
}
$applied = @()
if (Test-Path -LiteralPath $config.Marker -PathType Leaf) {
    $applied = @(Get-Content -LiteralPath $config.Marker -Encoding UTF8 | ForEach-Object { $_.Trim() } | Where-Object { $_ })
}
$installed = @(Invoke-BscsCli -Config $config -Arguments @("--list-extensions"))
$skipped = 0
foreach ($line in Get-Content -LiteralPath $list -Encoding UTF8) {
    $line = $line.Trim()
    if ($line -match '^#\s*skipped\s') {
        $skipped++
        continue
    }
    if ($line.Length -eq 0 -or $line.StartsWith("#")) {
        continue
    }
    $fields = $line -split "\s+"
    $spec, $platform, $sha, $file = $fields[0], $fields[1], $fields[2], $fields[3]
    $id = $spec.Substring(0, $spec.LastIndexOf("@"))
    if ($applied -contains $id) {
        continue
    }
    if ($installed -contains $id) {
        Write-Output "default extension already installed: $id"
    }
    else {
        $vsix = Join-Path $dir $file
        if (-not (Test-BscsFileHash -Path $vsix -Sha256 $sha)) {
            throw "SHA-256 mismatch or missing file: $vsix"
        }
        Invoke-BscsCli -Config $config -Arguments @("--install-extension", $vsix, "--force") | Out-Null
        if (-not (@(Invoke-BscsCli -Config $config -Arguments @("--list-extensions")) -contains $id)) {
            throw "default extension is not installed: $id"
        }
        Write-Output "installed default extension: $spec ($platform)"
    }
    $applied += $id
    Write-BscsTextFile -Path $config.Marker -Content (($applied -join "`n") + "`n")
}
if ($skipped -gt 0) {
    Write-Output "warning: download skipped $skipped default extension(s) (""# skipped"" lines in $list); install again with a kit that has them"
}
Write-Output "default extensions applied"

if ($Extension) {
    Invoke-BscsCli -Config $config -Arguments @("--install-extension", $Extension, "--force")
}

# Extensions installed with the CLI are not registered as language packs, so switching the display
# language would need a marketplace reinstall (network access). Register them on every run; with
# -Locale, also set the display language in User\argv.json.
$lpArgs = @((Join-Path $config.Root "scripts\lib\language-packs.mjs"), $config.UserDataDir, $config.ExtensionsDir)
if ($Locale) {
    $lpArgs += @("--locale", $Locale)
}
& $config.NodeExe @lpArgs
if ($LASTEXITCODE -ne 0) {
    throw "failed to register language packs"
}

# The installation succeeded: the archive is no longer needed (about 300 MiB).
$archive = Join-Path $config.PackagesDir (Get-BscsAssetName -Config $config -Type $type)
if (Test-Path -LiteralPath $archive -PathType Leaf) {
    Remove-Item -LiteralPath $archive -Force
    Write-Output "removed the release archive: $archive"
}
if ($Prune) {
    foreach ($dir in @(Get-ChildItem -LiteralPath $config.BaseDir -Directory -Filter "code-server-*" -ErrorAction SilentlyContinue)) {
        if ($dir.Name -ne ("code-server-" + $config.Version)) {
            Remove-Item -LiteralPath $dir.FullName -Recurse -Force
            Write-Output "pruned $($dir.FullName)"
        }
    }
    foreach ($file in @(Get-ChildItem -LiteralPath $config.PackagesDir -File -Filter "code-server-*.tar.gz" -ErrorAction SilentlyContinue)) {
        if (-not $file.Name.StartsWith("code-server-" + $config.Version + "-")) {
            Remove-Item -LiteralPath $file.FullName -Force
            Write-Output "pruned $($file.FullName)"
        }
    }
}

Write-Output "configuration: $($config.ConfigFile)"
Write-Output "version: $(@(Invoke-BscsCli -Config $config -Arguments @('--version'))[0])"
