<#
.SYNOPSIS
  One-line installer for the bili CLI on Windows (no Go toolchain required).

.DESCRIPTION
  Downloads the latest prebuilt Windows archive from GitHub Releases, verifies
  its SHA256 checksum, installs bili.exe to %LOCALAPPDATA%\bili, and adds it
  to the current user's PATH (no Administrator privileges required).

.EXAMPLE
  irm https://raw.githubusercontent.com/venciallee/bilibili-agent-skill/main/scripts/install.ps1 | iex

.EXAMPLE
  $env:BILI_INSTALL_SKILLS = "1"; irm https://raw.githubusercontent.com/venciallee/bilibili-agent-skill/main/scripts/install.ps1 | iex
#>

[CmdletBinding()]
param(
  [string]$Version = $env:VERSION,
  [string]$InstallDir = $(if ($env:INSTALL_DIR) { $env:INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA "bili" }),
  [string]$Mirror = $env:BILI_MIRROR,
  [switch]$WithSkills,
  [string]$SkillsDir = $(if ($env:SKILLS_DIR) { $env:SKILLS_DIR } else { Join-Path $HOME ".claude\skills" })
)

$ErrorActionPreference = "Stop"

$Repo = if ($env:BILI_REPO) { $env:BILI_REPO } else { "venciallee/bilibili-agent-skill" }
$ReleaseBase = if ($env:BILI_RELEASE_BASE_URL) { $env:BILI_RELEASE_BASE_URL } else { "https://github.com/$Repo/releases" }
$ArchiveBase = if ($env:BILI_ARCHIVE_BASE_URL) { $env:BILI_ARCHIVE_BASE_URL } else { "https://github.com/$Repo/archive/refs" }

if (-not $WithSkills -and $env:BILI_INSTALL_SKILLS -eq "1") {
  $WithSkills = $true
}

function Apply-Mirror([string]$Url) {
  if (-not $Mirror) { return $Url }
  $prefix = if ($Mirror.EndsWith("/")) { $Mirror } else { "$Mirror/" }
  return "$prefix$Url"
}

function Get-Arch {
  try {
    $osArch = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString().ToLowerInvariant()
    switch ($osArch) {
      "x64"   { return "amd64" }
      "arm64" { return "arm64" }
    }
  } catch { }
  switch ($env:PROCESSOR_ARCHITECTURE.ToUpperInvariant()) {
    "AMD64" { return "amd64" }
    "ARM64" { return "arm64" }
    default { throw "暂不支持当前架构 ($env:PROCESSOR_ARCHITECTURE)，请改用 go install github.com/$Repo/cmd/bili@latest" }
  }
}

function Resolve-Version {
  if ($Version) {
    if ($Version.StartsWith("v")) { return $Version }
    return "v$Version"
  }
  try {
    $req = [System.Net.HttpWebRequest]::Create((Apply-Mirror "$ReleaseBase/latest"))
    $req.Method = "HEAD"
    $req.AllowAutoRedirect = $true
    $req.UserAgent = "bili-installer"
    $resp = $req.GetResponse()
    $finalUri = $resp.ResponseUri.AbsoluteUri
    $resp.Close()
    if ($finalUri -match "/tag/([^/?#]+)") {
      return $Matches[1]
    }
  } catch { }

  throw "暂时没有找到已发布的预编译 Release ($ReleaseBase/latest)。如国内网络受限可设置 `$env:BILI_MIRROR，或用 go install github.com/$Repo/cmd/bili@latest"
}

$Arch = Get-Arch
$Tag = Resolve-Version
$Ver = $Tag.TrimStart("v")
$Archive = "bili_${Ver}_windows_${Arch}.zip"
$DownloadUrl = Apply-Mirror "$ReleaseBase/download/$Tag/$Archive"
$ChecksumUrl = Apply-Mirror "$ReleaseBase/download/$Tag/checksums.txt"

$TmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("bili-install-" + [System.Guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $TmpDir -Force | Out-Null

try {
  $ZipPath = Join-Path $TmpDir $Archive
  Write-Host "正在下载 bili $Tag (windows/$Arch)..."
  Invoke-WebRequest -Uri $DownloadUrl -OutFile $ZipPath -UseBasicParsing

  $ChecksumPath = Join-Path $TmpDir "checksums.txt"
  try {
    Invoke-WebRequest -Uri $ChecksumUrl -OutFile $ChecksumPath -UseBasicParsing
    $line = Get-Content $ChecksumPath | Where-Object { $_ -match ("\s+\*?" + [regex]::Escape($Archive) + "$") } | Select-Object -First 1
    if ($line) {
      $expected = ($line -split "\s+")[0].ToLowerInvariant()
      $actual = (Get-FileHash -Path $ZipPath -Algorithm SHA256).Hash.ToLowerInvariant()
      if ($expected -ne $actual) {
        throw "SHA256 校验失败（期望 $expected，实际 $actual），已中止安装。"
      }
      Write-Host "SHA256 校验通过。"
    }
  } catch [System.Net.WebException] {
    # Ignore missing checksums file on custom mirrors
  }

  $ExtractDir = Join-Path $TmpDir "extract"
  Expand-Archive -Path $ZipPath -DestinationPath $ExtractDir -Force

  New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
  $TargetExe = Join-Path $InstallDir "bili.exe"
  Copy-Item -Path (Join-Path $ExtractDir "bili.exe") -Destination $TargetExe -Force

  $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
  $segments = if ($userPath) { $userPath -split ";" | Where-Object { $_ } } else { @() }
  if ($segments -notcontains $InstallDir) {
    $newUserPath = ($segments + $InstallDir) -join ";"
    [Environment]::SetEnvironmentVariable("Path", $newUserPath, "User")
    Write-Host "已将 $InstallDir 添加到用户 PATH（新开终端后生效）。"
  }
  if (($env:Path -split ";") -notcontains $InstallDir) {
    $env:Path = "$InstallDir;$env:Path"
  }

  $verOut = & $TargetExe version
  Write-Host "已安装到 $TargetExe（$verOut）"

  if ($WithSkills) {
    Write-Host "正在下载并安装 13 个 bili-* skill 到 $SkillsDir..."
    $SrcZip = Join-Path $TmpDir "repo.zip"
    try {
      Invoke-WebRequest -Uri (Apply-Mirror "$ArchiveBase/tags/$Tag.zip") -OutFile $SrcZip -UseBasicParsing
    } catch {
      Invoke-WebRequest -Uri (Apply-Mirror "$ArchiveBase/heads/main.zip") -OutFile $SrcZip -UseBasicParsing
    }
    $SrcExtract = Join-Path $TmpDir "src"
    Expand-Archive -Path $SrcZip -DestinationPath $SrcExtract -Force
    $RepoRoot = Get-ChildItem -Path $SrcExtract -Directory | Select-Object -First 1
    New-Item -ItemType Directory -Path $SkillsDir -Force | Out-Null
    Get-ChildItem -Path (Join-Path $RepoRoot.FullName "skills") -Filter "bili-*" -Directory | ForEach-Object {
      Copy-Item -Path $_.FullName -Destination $SkillsDir -Recurse -Force
    }
    Write-Host "已安装 13 个 skill 到 $SkillsDir"
  }

  Write-Host "可以直接运行：bili --help"
} finally {
  Remove-Item -Path $TmpDir -Recurse -Force -ErrorAction SilentlyContinue
}
