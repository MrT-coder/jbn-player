# Builds the release asset dist/jbn-player-windows-x64.zip (exe only; libmpv is
# downloaded by install.ps1). Upload it to a GitHub Release, e.g.:
#   ./package.ps1 v0.7.0; gh release create v0.7.0 dist/jbn-player-windows-x64.zip
param([Parameter(Mandatory = $true)][ValidatePattern('^v\d+\.\d+\.\d+$')][string]$Version)
$ErrorActionPreference = "Stop"
./build.ps1 $Version
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
New-Item -ItemType Directory -Force dist | Out-Null
Compress-Archive -Force -Path bin/jbn-player.exe, LICENSE -DestinationPath dist/jbn-player-windows-x64.zip
Write-Host "OK -> dist/jbn-player-windows-x64.zip"
