# APKeiz Toolchain Downloader & Setup Script for Windows
$ErrorActionPreference = "Continue"

Write-Host "==========================================================" -ForegroundColor Cyan
Write-Host "         APKeiz Toolchain Setup & Downloader             " -ForegroundColor Green
Write-Host "==========================================================" -ForegroundColor Cyan

$ToolsDir = Join-Path $PSScriptRoot "..\tools"
if (!(Test-Path $ToolsDir)) {
    New-Item -ItemType Directory -Force -Path $ToolsDir | Out-Null
}

$Jars = @{
    "android.jar" = "https://raw.githubusercontent.com/HashShin/H2APK/main/tools/android.jar";
    "d8.jar" = "https://raw.githubusercontent.com/HashShin/H2APK/main/tools/d8.jar";
    "apksigner.jar" = "https://raw.githubusercontent.com/HashShin/H2APK/main/tools/apksigner.jar";
    "bundletool.jar" = "https://raw.githubusercontent.com/HashShin/H2APK/main/tools/bundletool.jar"
}

foreach ($item in $Jars.GetEnumerator()) {
    $target = Join-Path $ToolsDir $item.Key
    if (Test-Path $target) {
        Write-Host "[OK] $($item.Key) already present." -ForegroundColor Green
    } else {
        Write-Host "[DOWNLOADING] $($item.Key) from $($item.Value)..." -ForegroundColor Yellow
        try {
            Invoke-WebRequest -Uri $item.Value -OutFile $target -UseBasicParsing
            Write-Host "[SUCCESS] $($item.Key) downloaded." -ForegroundColor Green
        } catch {
            Write-Host "[WARNING] Could not download $($item.Key): $_" -ForegroundColor Red
        }
    }
}

Write-Host "`nChecking CLI Tools in PATH..." -ForegroundColor Cyan
$reqTools = @("javac", "aapt2", "zipalign", "zip", "go")
foreach ($t in $reqTools) {
    if (Get-Command $t -ErrorAction SilentlyContinue) {
        Write-Host "[FOUND] $t is available in PATH." -ForegroundColor Green
    } else {
        Write-Host "[MISSING] $t is NOT found in PATH. Install via winget or scoop." -ForegroundColor Yellow
    }
}

Write-Host "`nSetup complete! You can run 'go run main.go' to launch APKeiz." -ForegroundColor Cyan
