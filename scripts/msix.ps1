# Builds dist/AFKed.msix for the Microsoft Store on Windows (CI or a dev PC).
# Requires the Windows SDK (makeappx.exe). The Store signs the package; an
# unsigned .msix is what you upload in Partner Center.
#
#   pwsh scripts/msix.ps1 -Version 0.5.0 -IdentityName X -Publisher "CN=..." -PublisherDisplay "AFKed"
param(
  [Parameter(Mandatory=$true)][string]$Version,
  [string]$IdentityName = "AFKed.Development",
  [string]$Publisher = "CN=AFKed Development",
  [string]$PublisherDisplay = "AFKed"
)
$ErrorActionPreference = "Stop"
$v = ($Version -replace '-.*$','')
if (($v.Split('.')).Count -eq 3) { $v = "$v.0" }
$stage = "dist/msix"
Remove-Item -Recurse -Force $stage -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force "$stage/Assets" | Out-Null
Copy-Item dist/AFKed.exe $stage/
Copy-Item packaging/msix/Assets/* "$stage/Assets/"
(Get-Content packaging/msix/AppxManifest.xml.tmpl -Raw) `
  -replace '__IDENTITY_NAME__', $IdentityName `
  -replace '__PUBLISHER__', $Publisher `
  -replace '__PUBLISHER_DISPLAY__', $PublisherDisplay `
  -replace '__VERSION__', $v | Set-Content -Encoding utf8 "$stage/AppxManifest.xml"
$makeappx = Get-ChildItem "${env:ProgramFiles(x86)}\Windows Kits\10\bin\*\x64\makeappx.exe" | Sort-Object FullName -Descending | Select-Object -First 1
if (-not $makeappx) { throw "makeappx.exe not found (install the Windows SDK)" }
& $makeappx.FullName pack /o /d $stage /p dist/AFKed.msix
if ($LASTEXITCODE -ne 0) { throw "makeappx failed" }
Get-Item dist/AFKed.msix | Select-Object Name, Length
