# Install spotigo on Windows: the binary in %LOCALAPPDATA%\Spotigo, an icon, and a Start Menu shortcut.
# Needs Go (see go.mod for the version) and Google Chrome.
#
# usage (PowerShell): powershell -ExecutionPolicy Bypass -File scripts\install-windows.ps1
$ErrorActionPreference = "Stop"

$Here = Split-Path -Parent $PSScriptRoot
$InstallDir = Join-Path $env:LOCALAPPDATA "Spotigo"
$Shortcut = Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs\Spotigo.lnk"
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null

Write-Host "building spotigo"
Push-Location $Here
try {
    # the console build is for the command line; the windowsgui build has no console window and is what the shortcut runs
    go build -trimpath -o (Join-Path $InstallDir "spotigo.exe") ./cmd/spotigo
    go build -trimpath -ldflags "-H=windowsgui" -o (Join-Path $InstallDir "spotigo-app.exe") ./cmd/spotigo
    go run ./tools/icon -ico (Join-Path $InstallDir "spotigo.ico")
}
finally {
    Pop-Location
}

Write-Host "creating the Start Menu shortcut"
$Shell = New-Object -ComObject WScript.Shell
$Link = $Shell.CreateShortcut($Shortcut)
$Link.TargetPath = Join-Path $InstallDir "spotigo-app.exe"
$Link.Arguments = "run"
$Link.IconLocation = Join-Path $InstallDir "spotigo.ico"
$Link.Description = "Spotify web player in its own window"
$Link.Save()

Write-Host "fetching the Blockify ad blocker"
$Commit = "14308602c93ed2974190bbeca38f0edb3b90b493"
$Upstream = if ($env:BLOCKIFY_REPO) { $env:BLOCKIFY_REPO } else { "https://github.com/dhanur2/spotify-ad-blocker-extension-blockify.git" }
$SpotigoDir = if ($env:SPOTIGO_HOME) { $env:SPOTIGO_HOME } else { Join-Path $env:USERPROFILE ".spotigo" }
$ExtensionDir = Join-Path $SpotigoDir "extension"
$Work = Join-Path ([System.IO.Path]::GetTempPath()) ("spotigo-" + [guid]::NewGuid())
try {
    git clone --quiet --no-checkout $Upstream (Join-Path $Work "src")
    git -C (Join-Path $Work "src") checkout --quiet $Commit
    git -C (Join-Path $Work "src") apply (Join-Path $Here "patches\blockify-spotify-only.patch")
    if (Test-Path $ExtensionDir) { Remove-Item -Recurse -Force $ExtensionDir }
    New-Item -ItemType Directory -Force -Path $ExtensionDir | Out-Null
    Copy-Item -Recurse -Force -Path (Join-Path $Work "src\*") -Destination $ExtensionDir
    Remove-Item -Recurse -Force -ErrorAction SilentlyContinue (Join-Path $ExtensionDir ".git"), (Join-Path $ExtensionDir ".github")
}
finally {
    if (Test-Path $Work) { Remove-Item -Recurse -Force $Work }
}
Write-Host "done: start Spotigo from the Start Menu, or run: $InstallDir\spotigo.exe"
