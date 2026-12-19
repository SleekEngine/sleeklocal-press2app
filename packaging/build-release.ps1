<#
.SYNOPSIS
    Builds SleekLocal Press2App release artifacts strictly inside .local/release/v<Version>/ (never committed).

.DESCRIPTION
    1. Builds the Vite + TypeScript + React frontend bundle (unless -SkipFrontend is set).
    2. Generates pure-Go native Windows PE .syso resources (press2app.ico + SleekEngine version metadata + manifest).
    3. Compiles stripped CGO_ENABLED=0 binaries (slpress2app.exe, slpress2appd.exe, slpress2app-desktop.exe).
    4. Enforces the 0-SQLite thin-client boundary and verifies PE metadata on all 3 binaries.
    5. Packages SleekLocal-Press2App-v<Version>-windows-amd64-portable.zip and builds the zero-admin Inno Setup .exe installer (if ISCC.exe is found, or fails when -RequireInstaller is set).
    6. Writes SHA256SUMS.txt and optionally signs SHA256SUMS.txt.minisig (when -Sign is passed and a signing key is available).
#>
[CmdletBinding()]
param(
    [string]$Version = "0.1.0",
    [string]$OutputDir = "",
    [string]$InnoCompiler = "",
    [switch]$SkipFrontend,
    [switch]$SkipInstaller,
    [switch]$RequireInstaller,
    [switch]$Sign,
    [switch]$KeepSyso
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$cleanVersion = $Version.Trim().TrimStart("v", "V")
if ([string]::IsNullOrWhiteSpace($cleanVersion)) {
    throw "Version cannot be empty."
}

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
if ([string]::IsNullOrWhiteSpace($OutputDir)) {
    $OutputDir = Join-Path $repoRoot ".local\release\v$cleanVersion"
}

$localGo = Join-Path $repoRoot ".local\toolchain\go\bin\go.exe"
if (Test-Path $localGo) {
    $tc = Join-Path $repoRoot ".local\toolchain"
    $env:GOROOT = Join-Path $tc "go"
    $env:GOPATH = Join-Path $tc "gopath"
    $env:GOCACHE = Join-Path $tc "gocache"
    $env:GOMODCACHE = Join-Path $tc "gomodcache"
    $env:GOTMPDIR = Join-Path $tc "gotmp"
    $env:TEMP = $env:GOTMPDIR
    $env:TMP = $env:GOTMPDIR
    $env:GOTOOLCHAIN = "local"
    $goExe = $localGo
} else {
    $goExe = (Get-Command go -ErrorAction Stop).Source
}

$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = "amd64"

$binDir = Join-Path $OutputDir "bin"
$portableStage = Join-Path $OutputDir "portable-stage"
$releaseMarker = Join-Path $OutputDir ".press2app-release-dir"
if (Test-Path $OutputDir) {
    $existingItems = @(Get-ChildItem -Path $OutputDir -Force -ErrorAction SilentlyContinue)
    $isDefaultReleaseDir = $OutputDir.StartsWith((Join-Path $repoRoot ".local\release"), [System.StringComparison]::OrdinalIgnoreCase)
    if ($existingItems.Count -gt 0 -and -not $isDefaultReleaseDir -and -not (Test-Path $releaseMarker)) {
        throw "Refusing to wipe non-empty custom OutputDir '$OutputDir' that was not created by build-release.ps1."
    }
    Remove-Item -Recurse -Force $OutputDir
}
New-Item -ItemType Directory -Force -Path $binDir, $portableStage | Out-Null
Set-Content -Path $releaseMarker -Value "v$cleanVersion" -Encoding Ascii

Push-Location $repoRoot
try {
    if (-not $SkipFrontend) {
        Write-Host "==> [1/6] Building lightweight Vite + TypeScript + React frontend..." -ForegroundColor Cyan
        Push-Location (Join-Path $repoRoot "cmd\slpress2app-desktop\frontend")
        try {
            & npm.cmd run build
            if ($LASTEXITCODE -ne 0) { throw "frontend build failed with exit code $LASTEXITCODE" }
        } finally {
            Pop-Location
        }
    }

    Write-Host "==> [2/6] Generating native Windows PE .syso resources (version $cleanVersion)..." -ForegroundColor Cyan
    & $goExe run ./tools/gen-syso -version $cleanVersion
    if ($LASTEXITCODE -ne 0) { throw "gen-syso failed with exit code $LASTEXITCODE" }

    Write-Host "==> [3/6] Building stripped CGO_ENABLED=0 Windows binaries..." -ForegroundColor Cyan
    $cliLdflags = "-s -w -X main.Version=$cleanVersion"
    $guiLdflags = "-H=windowsgui -s -w -X main.Version=$cleanVersion"

    $cliExe = Join-Path $binDir "slpress2app.exe"
    $daemonExe = Join-Path $binDir "slpress2appd.exe"
    $desktopExe = Join-Path $binDir "slpress2app-desktop.exe"

    & $goExe build -trimpath "-ldflags=$cliLdflags" -o $cliExe ./cmd/slpress2app
    if ($LASTEXITCODE -ne 0) { throw "build cmd/slpress2app failed" }

    & $goExe build -trimpath "-ldflags=$guiLdflags" -o $daemonExe ./cmd/slpress2appd
    if ($LASTEXITCODE -ne 0) { throw "build cmd/slpress2appd failed" }

    & $goExe build -tags "desktop,production" -trimpath "-ldflags=$guiLdflags" -o $desktopExe ./cmd/slpress2app-desktop
    if ($LASTEXITCODE -ne 0) { throw "build cmd/slpress2app-desktop failed" }

    Write-Host "==> [4/6] Verifying 0-SQLite thin-client boundary & PE metadata..." -ForegroundColor Cyan
    $cliDeps = & $goExe list -deps ./cmd/slpress2app
    if ($LASTEXITCODE -ne 0) { throw "go list -deps ./cmd/slpress2app failed" }
    $cliBad = @($cliDeps | Where-Object { $_ -match "modernc\.org/sqlite|github\.com/SleekEngine/sleeklocal-press2app/internal/state" })
    if ($cliBad.Count -gt 0) {
        throw "Forbidden SQLite/state dependency in cmd/slpress2app: $($cliBad -join ', ')"
    }
    $cliMods = (& $goExe version -m $cliExe) -join "`n"
    if ($cliMods -match "modernc\.org/sqlite") {
        throw "modernc.org/sqlite found in compiled slpress2app.exe"
    }

    $desktopDeps = & $goExe list -tags "desktop,production" -deps ./cmd/slpress2app-desktop
    if ($LASTEXITCODE -ne 0) { throw "go list -deps ./cmd/slpress2app-desktop failed" }
    $desktopBad = @($desktopDeps | Where-Object { $_ -match "modernc\.org/sqlite|github\.com/SleekEngine/sleeklocal-press2app/internal/state" })
    if ($desktopBad.Count -gt 0) {
        throw "Forbidden SQLite/state dependency in cmd/slpress2app-desktop: $($desktopBad -join ', ')"
    }
    $desktopMods = (& $goExe version -m $desktopExe) -join "`n"
    if ($desktopMods -match "modernc\.org/sqlite") {
        throw "modernc.org/sqlite found in compiled slpress2app-desktop.exe"
    }

    foreach ($binPath in @($cliExe, $daemonExe, $desktopExe)) {
        $vi = (Get-Item $binPath).VersionInfo
        if ($vi.ProductName -ne "SleekLocal Press2App" -or $vi.CompanyName -ne "SleekEngine") {
            throw "$(Split-Path -Leaf $binPath) missing expected PE metadata: ProductName='$($vi.ProductName)' CompanyName='$($vi.CompanyName)'"
        }
        Write-Host ("    PE OK: {0} -> Product={1} | Company={2} | Version={3}" -f (Split-Path -Leaf $binPath), $vi.ProductName, $vi.CompanyName, $vi.ProductVersion)
    }

    Copy-Item -Force $cliExe, $daemonExe, $desktopExe $OutputDir
    Copy-Item -Force $cliExe, $daemonExe, $desktopExe $portableStage
    Copy-Item -Force (Join-Path $repoRoot "LICENSE"), (Join-Path $repoRoot "README.md") $portableStage
    Copy-Item -Force (Join-Path $repoRoot "internal\tray\assets\press2app.ico") $portableStage

    Write-Host "==> [5/6] Packaging portable .zip and zero-admin Inno Setup installer..." -ForegroundColor Cyan
    $portableZipName = "SleekLocal-Press2App-v$cleanVersion-windows-amd64-portable.zip"
    $portableZipPath = Join-Path $OutputDir $portableZipName
    Compress-Archive -Path (Join-Path $portableStage "*") -DestinationPath $portableZipPath -CompressionLevel Optimal -Force
    Remove-Item -Recurse -Force $portableStage

    $isccPath = $InnoCompiler
    if ([string]::IsNullOrWhiteSpace($isccPath)) {
        $candidates = @(
            (Join-Path $repoRoot ".local\tools\inno\ISCC.exe"),
            (Join-Path $repoRoot ".local\tools\inno\app\ISCC.exe"),
            "C:\Program Files (x86)\Inno Setup 6\ISCC.exe",
            "C:\Program Files\Inno Setup 6\ISCC.exe"
        )
        foreach ($c in $candidates) {
            if (Test-Path $c) { $isccPath = $c; break }
        }
        if ([string]::IsNullOrWhiteSpace($isccPath)) {
            $cmdIscc = Get-Command ISCC.exe -ErrorAction SilentlyContinue
            if ($cmdIscc) { $isccPath = $cmdIscc.Source }
        }
    }

    $setupExeName = "SleekLocal-Press2App-v$cleanVersion-windows-amd64-setup.exe"
    if (-not $SkipInstaller) {
        if (-not [string]::IsNullOrWhiteSpace($isccPath) -and (Test-Path $isccPath)) {
            Write-Host "    Using Inno Setup compiler: $isccPath"
            & $isccPath `
                "/Q" `
                "/DMyAppVersion=$cleanVersion" `
                "/DBinDir=$binDir" `
                "/DOutDir=$OutputDir" `
                "/DRepoRoot=$repoRoot" `
                (Join-Path $repoRoot "packaging\sleeklocal-press2app.iss")
            if ($LASTEXITCODE -ne 0) { throw "ISCC.exe failed with exit code $LASTEXITCODE" }
        } elseif ($RequireInstaller) {
            throw "ISCC.exe not found (checked -InnoCompiler, .local\tools\inno, standard paths, PATH) and -RequireInstaller was set."
        } else {
            Write-Warning "ISCC.exe not found; skipping Inno Setup .exe build (portable .zip still generated)."
        }
    }

    Remove-Item -Recurse -Force $binDir

    Write-Host "==> [6/6] Writing SHA256SUMS.txt and optional Minisign signature..." -ForegroundColor Cyan
    $artifactNames = @(
        $setupExeName,
        $portableZipName,
        "slpress2app.exe",
        "slpress2appd.exe",
        "slpress2app-desktop.exe"
    )
    $sumLines = New-Object System.Collections.Generic.List[string]
    foreach ($name in $artifactNames) {
        $fp = Join-Path $OutputDir $name
        if (Test-Path $fp) {
            $hash = (Get-FileHash -Algorithm SHA256 -Path $fp).Hash.ToLowerInvariant()
            $sumLines.Add("$hash  $name")
        }
    }
    $sumsPath = Join-Path $OutputDir "SHA256SUMS.txt"
    $utf8NoBom = New-Object System.Text.UTF8Encoding($false)
    [System.IO.File]::WriteAllText($sumsPath, ($sumLines -join "`n") + "`n", $utf8NoBom)

    if ($Sign) {
        $localKey = Join-Path $repoRoot ".local\keys\minisign-current.key"
        if ((Test-Path $localKey) -or -not [string]::IsNullOrWhiteSpace($env:SLEEK_MINISIGN_KEY)) {
            & $goExe run ./tools/sign-manifest -version "v$cleanVersion" -sign-file $sumsPath
            if ($LASTEXITCODE -ne 0) { throw "sign-manifest -sign-file failed" }
            & $goExe run ./tools/sign-manifest -verify-file $sumsPath
            if ($LASTEXITCODE -ne 0) { throw "sign-manifest -verify-file failed" }
        } else {
            Write-Warning "No local signing key (.local\keys\minisign-current.key) or SLEEK_MINISIGN_KEY env var found; skipping .minisig generation."
        }
    }

    Write-Host ""
    Write-Host "Release v$cleanVersion artifacts ready in: $OutputDir" -ForegroundColor Green
    Get-ChildItem -Path $OutputDir -File | Sort-Object Name | ForEach-Object {
        $mb = [math]::Round($_.Length / 1MB, 2)
        Write-Host ("  {0,-54} {1,7} MB" -f $_.Name, $mb)
    }
} finally {
    if (-not $KeepSyso) {
        & $goExe run ./tools/gen-syso -clean | Out-Null
    }
    Pop-Location
}
