# Kiosk CLI PowerShell installer (Windows x64 & arm64)
# Usage:
#   powershell -ExecutionPolicy ByPass -c "irm https://github.com/du0wen/kiosk/releases/latest/download/kiosk-cli-installer.ps1 | iex"
$ErrorActionPreference = "Stop"

$Repo = if ($env:KIOSK_GITHUB_REPO) { $env:KIOSK_GITHUB_REPO } else { "du0wen/kiosk" }
$InstallDir = if ($env:KIOSK_INSTALL_DIR) { $env:KIOSK_INSTALL_DIR } else { Join-Path $HOME ".kiosk\bin" }
$BaseUrl = if ($env:KIOSK_RELEASE_BASE_URL) { $env:KIOSK_RELEASE_BASE_URL.TrimEnd('/') } else { "https://github.com/$Repo/releases/download" }

$ArchRaw = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString().ToLowerInvariant()
$Arch = switch ($ArchRaw) {
  "x64"   { "amd64" }
  "arm64" { "arm64" }
  default { throw "Unsupported Windows architecture: $ArchRaw" }
}

if ($env:KIOSK_VERSION) {
  $Tag = if ($env:KIOSK_VERSION.StartsWith("v")) { $env:KIOSK_VERSION } else { "v$($env:KIOSK_VERSION)" }
} else {
  $Latest = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest"
  $Tag = $Latest.tag_name
}

$Ver = $Tag.TrimStart("v")
$Asset = "kiosk_${Ver}_windows_${Arch}.zip"
$TmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("kiosk-install-" + [System.Guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $TmpDir -Force | Out-Null

try {
  $ZipPath = Join-Path $TmpDir $Asset
  $SumsPath = Join-Path $TmpDir "checksums.txt"
  Invoke-WebRequest -Uri "$BaseUrl/$Tag/$Asset" -OutFile $ZipPath -UseBasicParsing
  Invoke-WebRequest -Uri "$BaseUrl/$Tag/checksums.txt" -OutFile $SumsPath -UseBasicParsing

  $Expected = $null
  foreach ($line in Get-Content $SumsPath) {
    if ($line -match "^([0-9a-fA-F]{64})\s+\*?$([Regex]::Escape($Asset))$") {
      $Expected = $Matches[1].ToLowerInvariant()
      break
    }
  }
  if (-not $Expected) {
    throw "SHA-256 entry for $Asset not found in checksums.txt"
  }

  $Actual = (Get-FileHash -Path $ZipPath -Algorithm SHA256).Hash.ToLowerInvariant()
  if ($Actual -ne $Expected) {
    throw "SHA-256 mismatch for ${Asset}: expected $Expected, got $Actual"
  }

  $ExtractDir = Join-Path $TmpDir "unpack"
  Expand-Archive -LiteralPath $ZipPath -DestinationPath $ExtractDir -Force
  New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
  Copy-Item -LiteralPath (Join-Path $ExtractDir "kiosk.exe") -Destination (Join-Path $InstallDir "kiosk.exe") -Force

  $UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
  if (-not ($UserPath -split ";" | Where-Object { $_ -eq $InstallDir })) {
    [Environment]::SetEnvironmentVariable("Path", "$InstallDir;$UserPath", "User")
    $env:Path = "$InstallDir;$env:Path"
  }
  Write-Host "Installed kiosk $Tag to $InstallDir\kiosk.exe"
} finally {
  Remove-Item -LiteralPath $TmpDir -Recurse -Force -ErrorAction SilentlyContinue
}
