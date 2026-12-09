<#
.SYNOPSIS
  install.ps1 - install the Pigeon binary from GitHub releases (Windows).

.DESCRIPTION
  One-liner from a PowerShell prompt:

    irm https://raw.githubusercontent.com/mars-base/pigeon/main/scripts/install.ps1 | iex

  Downloads the release asset for this machine into %LOCALAPPDATA%\Pigeon-Mail,
  verifies it runs, and drops a Desktop icon plus a Start Menu shortcut. Nothing
  needs administrator rights: a per-user install never writes to Program Files.

  Pigeon has no installer or uninstaller - to remove it, quit Pigeon, delete
  %LOCALAPPDATA%\Pigeon-Mail, both shortcuts, and the PATH entry.

.PARAMETER Version
  Install a specific release tag (e.g. v0.1.0) instead of the latest release.

.PARAMETER Prefix
  Install directory (default: %LOCALAPPDATA%\Pigeon-Mail).

.PARAMETER NoShortcut
  Do not create a Start Menu shortcut.

.PARAMETER NoDesktopIcon
  Do not create a Desktop shortcut.

.PARAMETER AddPath
  Add the install directory to the user PATH so `pigeon` runs from a terminal.
  Off by default: the Desktop icon is how Pigeon is meant to be launched.
#>
[CmdletBinding()]
param(
  [string]$Version = '',
  [string]$Prefix = '',
  [switch]$NoShortcut,
  [switch]$NoDesktopIcon,
  [switch]$AddPath
)

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

$Repo = 'mars-base/pigeon'
$Bin  = 'pigeon'

function Info  { param([string]$Message) Write-Host "==> $Message" -ForegroundColor Cyan }
function Warn  { param([string]$Message) Write-Host "warning: $Message" -ForegroundColor Yellow }
function Die   {
  param([string]$Message)
  Write-Host "error: $Message" -ForegroundColor Red
  # Throwing rather than exiting: `exit` here would end the session and skip
  # the finally block that removes the temporary download directory.
  throw $Message
}

# Windows PowerShell 5.1 still defaults to SSL3/TLS1.0, which GitHub rejects.
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

# ---------------------------------------------------------------------------
# Architecture
# ---------------------------------------------------------------------------

# PROCESSOR_ARCHITECTURE describes the running process, and an x64 PowerShell
# on ARM64 hardware reports AMD64 while running under emulation. The CPU
# itself is the better source: Win32_Processor.Architecture is 9 for x64 and
# 12 for ARM64, so this picks the native build on both.
function Get-PigeonArch {
  $cpu = Get-CimInstance Win32_Processor -ErrorAction SilentlyContinue |
    Select-Object -First 1 -ExpandProperty Architecture
  if ($cpu -eq 12) { return 'arm64' }
  if ($cpu -eq 9)  { return 'amd64' }
  switch ($env:PROCESSOR_ARCHITECTURE) {
    'ARM64' { return 'arm64' }
    'AMD64' { return 'amd64' }
    default { return $null }
  }
}

$Arch = Get-PigeonArch
if (-not $Arch) {
  Die ("unsupported architecture: " + $env:PROCESSOR_ARCHITECTURE +
    " - download a binary from https://github.com/$Repo/releases or build from source: go install github.com/$Repo/cmd/pigeon@latest")
}
if ($Arch -eq 'arm64' -and $env:PROCESSOR_ARCHITECTURE -eq 'AMD64') {
  Info 'x64 shell on ARM64 hardware - installing the native arm64 build'
}

# ---------------------------------------------------------------------------
# Version
# ---------------------------------------------------------------------------

if (-not $Version) {
  Info 'looking up the latest release'
  # The API is rate-limited per IP and the unauthenticated quota is easy to
  # exhaust on a shared or corporate network. github.com/releases/latest
  # redirects to the newest tag and is not rate-limited, so try it first and
  # keep the API as the fallback. Neither path is trusted blindly: a proxy or
  # captive portal can answer 200 with an unrelated page, so the result must
  # look like a tag before it is used.
  $tag = ''
  try {
    $resp = Invoke-WebRequest -Uri "https://github.com/$Repo/releases/latest" -MaximumRedirection 5 -UseBasicParsing -Headers @{ 'User-Agent' = 'pigeon-install' }
    # The final URL is .../releases/tag/vX.Y.Z. Windows PowerShell exposes it
    # as BaseResponse.ResponseUri; PowerShell 7 renamed it to
    # BaseResponse.RequestMessage.RequestUri.
    $final = $null
    if ($resp.BaseResponse) {
      if ($resp.BaseResponse.PSObject.Properties['ResponseUri']) {
        $final = $resp.BaseResponse.ResponseUri
      } elseif ($resp.BaseResponse.RequestMessage) {
        $final = $resp.BaseResponse.RequestMessage.RequestUri
      }
    }
    if ($final -and "$final" -match '/releases/tag/(v[0-9][^/]*)$') { $tag = $Matches[1] }
  } catch {
    $tag = ''
  }
  if (-not $tag) {
    try {
      $headers = @{ 'User-Agent' = 'pigeon-install' }
      if ($env:GITHUB_TOKEN) { $headers['Authorization'] = "Bearer $($env:GITHUB_TOKEN)" }
      $resp = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest" -Headers $headers
      if ($resp.tag_name -match '^v[0-9]') { $tag = $resp.tag_name }
    } catch {
      Write-Host "  (release lookup failed: $($_.Exception.Message))" -ForegroundColor DarkGray
    }
  }
  if ($tag) {
    $Version = $tag
  } else {
    Die ("could not determine the latest release; pass -Version vX.Y.Z, or build from source: " +
      "go install github.com/$Repo/cmd/pigeon@latest")
  }
}

$Asset = "$Bin-$Version-windows-$Arch.exe"
$Url   = "https://github.com/$Repo/releases/download/$Version/$Asset"

# The icon ships with the installer script rather than the release: it is one
# file for every version, and putting it in the repo keeps the release assets
# limited to the binaries themselves.
$IconUrl = "https://raw.githubusercontent.com/$Repo/main/scripts/pigeon.ico"

# ---------------------------------------------------------------------------
# Download and verify
# ---------------------------------------------------------------------------

# A running pigeon.exe locks its own file, so an upgrade would fail at the
# copy step with an opaque sharing violation.
if (Get-Process -Name $Bin -ErrorAction SilentlyContinue) {
  Die 'Pigeon is running - quit it first, then run this script again'
}

$Tmp = Join-Path ([IO.Path]::GetTempPath()) ("pigeon-install-" + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $Tmp -Force | Out-Null

try {
  Info "downloading $Url"
  $TmpExe = Join-Path $Tmp "$Bin.exe"
  try {
    Invoke-WebRequest -Uri $Url -OutFile $TmpExe -UseBasicParsing -Headers @{ 'User-Agent' = 'pigeon-install' }
  } catch {
    Die ("download failed - check that release $Version has a $Asset asset " +
      "(build from source: go install github.com/$Repo/cmd/pigeon@latest)")
  }

  # Invoke-WebRequest does not set the Mark-of-the-Web, but a file copied in
  # from elsewhere might carry one, and SmartScreen would then block both the
  # check below and the user's first double-click.
  Unblock-File -Path $TmpExe -ErrorAction SilentlyContinue

  # Run it before installing: a wrong-arch or corrupt download would otherwise
  # land in the install directory and only fail on the closing version check,
  # leaving a broken binary behind with no usable error. Start-Process keeps a
  # stderr write from being turned into a terminating error by the Stop
  # preference above.
  $probe = Start-Process -FilePath $TmpExe -ArgumentList 'version' -Wait -PassThru -NoNewWindow
  if ($probe.ExitCode -ne 0) {
    Die ("the downloaded $Asset does not run on this machine; reinstall with -Version, " +
      "or build from source: go install github.com/$Repo/cmd/pigeon@latest")
  }

  # -------------------------------------------------------------------------
  # Install
  # -------------------------------------------------------------------------

  if ($Prefix) {
    $Dir = $Prefix
  } else {
    # The binary lives outside the Desktop so the Desktop holds only the
    # shortcut; %LOCALAPPDATA% is the per-user place Windows expects apps to
    # keep their files, and it needs no administrator rights.
    $Dir = Join-Path $env:LOCALAPPDATA 'Pigeon-Mail'
  }
  $Target = Join-Path $Dir "$Bin.exe"

  try {
    New-Item -ItemType Directory -Path $Dir -Force | Out-Null
    Copy-Item -Path $TmpExe -Destination $Target -Force
  } catch {
    Die ("cannot write to $Dir - pick another directory with -Prefix `"$env:LOCALAPPDATA\Pigeon-Mail`"")
  }
  Unblock-File -Path $Target -ErrorAction SilentlyContinue

  # The Pigeon icon, next to the binary so the shortcuts can point at a file
  # that moves with the install. Best effort: a missing icon only costs the
  # shortcuts their picture, which the shell32 fallback below covers.
  $Icon = Join-Path $Dir 'pigeon.ico'
  try {
    Invoke-WebRequest -Uri $IconUrl -OutFile $Icon -UseBasicParsing -Headers @{ 'User-Agent' = 'pigeon-install' }
    Unblock-File -Path $Icon -ErrorAction SilentlyContinue
  } catch {
    Warn "could not download the icon; falling back to a Windows built-in one"
    $Icon = ''
  }

  # -------------------------------------------------------------------------
  # PATH
  # -------------------------------------------------------------------------

  # Off by default: a desktop user launches Pigeon from the icon, and a
  # per-user app directory in PATH is only useful to someone who wants to run
  # `pigeon` from a terminal. -AddPath opts in.
  if ($AddPath) {
    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    $entries = @()
    if ($userPath) { $entries = $userPath.Split(';') | Where-Object { $_ } }
    $already = $entries | Where-Object { $_.TrimEnd('\') -ieq $Dir.TrimEnd('\') }
    if ($already) {
      Info "$Dir is already in the user PATH"
    } else {
      $newPath = (@($entries) + $Dir) -join ';'
      [Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
      Info "added $Dir to the user PATH (open a new terminal to pick it up)"
    }
  }

  # -------------------------------------------------------------------------
  # Start Menu shortcut
  # -------------------------------------------------------------------------

  # Shortcuts prefer the downloaded pigeon.ico; shell32.dll,19 is the envelope
  # icon every Windows install ships, and stands in when the download failed.
  $IconLocation = if ($Icon) { "$Icon,0" } else { 'shell32.dll,19' }

  if (-not $NoShortcut) {
    try {
      $programs = Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs'
      $lnk = Join-Path $programs 'Pigeon-Mail.lnk'
      $shell = New-Object -ComObject WScript.Shell
      $sc = $shell.CreateShortcut($lnk)
      $sc.TargetPath = $Target
      $sc.WorkingDirectory = $Dir
      $sc.IconLocation = $IconLocation
      $sc.Description = 'Pigeon - local-first email client'
      $sc.Save()
      Info "created the Start Menu shortcut $lnk"
    } catch {
      Warn "could not create the Start Menu shortcut: $($_.Exception.Message)"
    }
  }

  # -------------------------------------------------------------------------
  # Desktop shortcut
  # -------------------------------------------------------------------------

  # GetFolderPath resolves the real Desktop even when OneDrive has redirected
  # it, and on a localized Windows where the folder is not named "Desktop".
  if (-not $NoDesktopIcon) {
    try {
      $desk = Join-Path ([Environment]::GetFolderPath('Desktop')) 'Pigeon-Mail.lnk'
      $shell = New-Object -ComObject WScript.Shell
      $sc = $shell.CreateShortcut($desk)
      $sc.TargetPath = $Target
      $sc.WorkingDirectory = $Dir
      $sc.IconLocation = $IconLocation
      $sc.Description = 'Pigeon - local-first email client'
      $sc.Save()
      Info "created the desktop icon $desk"
    } catch {
      Warn "could not create the desktop icon: $($_.Exception.Message)"
    }
  }

  $installed = (Start-Process -FilePath $Target -ArgumentList 'version' -Wait -PassThru -NoNewWindow).ExitCode
  Info "installed pigeon to $Target"
  Write-Host ''
  Write-Host 'Double-click the Pigeon-Mail icon on your Desktop,'
  Write-Host 'or use the Pigeon-Mail shortcut in the Start Menu.'
  Write-Host 'It opens http://127.0.0.1:8787 in your browser; quit it by closing that window.'
} catch {
  # Die already printed the message; this only keeps the exit code non-zero
  # after the finally block has cleaned up.
  exit 1
} finally {
  Remove-Item -Path $Tmp -Recurse -Force -ErrorAction SilentlyContinue
}
