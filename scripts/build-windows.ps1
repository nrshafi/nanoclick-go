<#
.SYNOPSIS
    Builds NanoClick Go for Windows 10/11 (amd64).

.DESCRIPTION
    Checks Go 1.26+, Bun/Node, and wails3, builds the frontend bundle, optionally
    regenerates Wails v3 TypeScript bindings, compiles nanoclick-go.exe, and
    optionally packages a portable zip containing portable.flag.

.PARAMETER Bindings
    Regenerate Wails v3 TypeScript bindings before building the frontend.

.PARAMETER Portable
    Create a portable zip archive with nanoclick-go.exe and portable.flag.

.PARAMETER SkipFrontend
    Skip frontend dependency installation and build (use existing frontend/dist).

.PARAMETER Version
    Version string used in portable archive naming. Defaults to 1.5.0.

.PARAMETER OutDir
    Output directory relative to repository root. Defaults to dist.
#>
[CmdletBinding()]
param(
    [switch]$Bindings,
    [switch]$Portable,
    [switch]$SkipFrontend,
    [string]$Version = '1.5.0',
    [string]$OutDir = 'dist'
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$FrontendDir = Join-Path $RepoRoot 'frontend'
$OutputRoot = Join-Path $RepoRoot $OutDir

function Write-Step {
    param([string]$Message)
    Write-Host "`n==> $Message" -ForegroundColor Cyan
}

function Assert-Command {
    param(
        [string]$Name,
        [string]$InstallHint
    )
    if (-not (Get-Command $Name -ErrorAction SilentlyContinue)) {
        throw "Required tool '$Name' was not found on PATH. $InstallHint"
    }
}

function Assert-GoVersion {
    param(
        [int]$MinMajor = 1,
        [int]$MinMinor = 26
    )
    Assert-Command -Name 'go' -InstallHint 'Install Go 1.26+ from https://go.dev/dl/'
    $raw = (& go version)
    if ($raw -notmatch 'go(\d+)\.(\d+)(?:\.(\d+))?') {
        throw "Unable to parse Go version string: $raw"
    }
    $major = [int]$Matches[1]
    $minor = [int]$Matches[2]
    if ($major -lt $MinMajor -or ($major -eq $MinMajor -and $minor -lt $MinMinor)) {
        throw "Go $MinMajor.$MinMinor+ is required, but found $raw."
    }
    Write-Host "Go: $raw" -ForegroundColor Green
}

function Resolve-FrontendTool {
    if (Get-Command 'bun' -ErrorAction SilentlyContinue) {
        $bunVer = (& bun --version)
        Write-Host "Frontend runtime: bun $bunVer" -ForegroundColor Green
        return 'bun'
    }
    if (Get-Command 'node' -ErrorAction SilentlyContinue) {
        Assert-Command -Name 'npm' -InstallHint 'Install Node.js LTS from https://nodejs.org/'
        $nodeVer = (& node --version)
        Write-Host "Frontend runtime: node $nodeVer (npm)" -ForegroundColor Green
        return 'npm'
    }
    throw 'Neither bun nor node/npm was found on PATH. Install Bun (https://bun.sh/) or Node.js.'
}

function Invoke-Checked {
    param(
        [string]$FilePath,
        [string[]]$Arguments,
        [string]$WorkingDirectory = $RepoRoot
    )
    Push-Location $WorkingDirectory
    try {
        & $FilePath @Arguments
        if ($LASTEXITCODE -ne 0) {
            throw "Command failed with exit code ${LASTEXITCODE}: $FilePath $($Arguments -join ' ')"
        }
    }
    finally {
        Pop-Location
    }
}

function Show-ArtifactSummary {
    param([string]$Path)
    $item = Get-Item -LiteralPath $Path
    $hash = (Get-FileHash -LiteralPath $Path -Algorithm SHA256).Hash.ToLowerInvariant()
    $sizeMB = [Math]::Round($item.Length / 1MB, 2)
    Write-Host ("  File   : {0}" -f $item.FullName)
    Write-Host ("  Size   : {0} MB ({1:N0} bytes)" -f $sizeMB, $item.Length)
    Write-Host ("  SHA256 : {0}" -f $hash)
}

Push-Location $RepoRoot
try {
    Write-Step 'Checking toolchain prerequisites'
    Assert-GoVersion -MinMajor 1 -MinMinor 26
    $frontendTool = Resolve-FrontendTool
    if ($Bindings) {
        Assert-Command -Name 'wails3' -InstallHint 'Install with: go install github.com/wailsapp/wails/v3/cmd/wails3@latest'
        $wailsVer = (& wails3 version)
        Write-Host "Wails CLI: $wailsVer" -ForegroundColor Green
    }

    if ($Bindings) {
        Write-Step 'Generating Wails v3 TypeScript bindings'
        Invoke-Checked -FilePath 'wails3' -Arguments @('generate', 'bindings', '-clean=true', '-ts')
    }

    if (-not $SkipFrontend) {
        if (-not (Test-Path -LiteralPath $FrontendDir)) {
            throw "Frontend directory not found: $FrontendDir"
        }
        Write-Step 'Building frontend assets'
        if ($frontendTool -eq 'bun') {
            $lockfile = Join-Path $FrontendDir 'bun.lock'
            $lockfileB = Join-Path $FrontendDir 'bun.lockb'
            if ((Test-Path -LiteralPath $lockfile) -or (Test-Path -LiteralPath $lockfileB)) {
                Invoke-Checked -FilePath 'bun' -Arguments @('install', '--frozen-lockfile') -WorkingDirectory $FrontendDir
            }
            else {
                Invoke-Checked -FilePath 'bun' -Arguments @('install') -WorkingDirectory $FrontendDir
            }
            Invoke-Checked -FilePath 'bun' -Arguments @('run', 'build') -WorkingDirectory $FrontendDir
        }
        else {
            $pkgLock = Join-Path $FrontendDir 'package-lock.json'
            if (Test-Path -LiteralPath $pkgLock) {
                Invoke-Checked -FilePath 'npm' -Arguments @('ci') -WorkingDirectory $FrontendDir
            }
            else {
                Invoke-Checked -FilePath 'npm' -Arguments @('install') -WorkingDirectory $FrontendDir
            }
            Invoke-Checked -FilePath 'npm' -Arguments @('run', 'build') -WorkingDirectory $FrontendDir
        }
    }

    Write-Step 'Compiling nanoclick-go.exe (Windows amd64)'
    New-Item -ItemType Directory -Force -Path $OutputRoot | Out-Null
    $exePath = Join-Path $OutputRoot 'nanoclick-go.exe'

    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'

    Invoke-Checked -FilePath 'go' -Arguments @('build', '-tags', 'production', '-trimpath', '-ldflags=-s -w -H windowsgui', '-o', $exePath, '.')

    if (-not (Test-Path -LiteralPath $exePath)) {
        $fallbackBin = Join-Path $RepoRoot 'bin\nanoclick-go.exe'
        if (Test-Path -LiteralPath $fallbackBin) {
            Copy-Item -LiteralPath $fallbackBin -Destination $exePath -Force
        }
        else {
            throw "Expected compiled binary at $exePath, but it was not produced."
        }
    }

    Write-Step 'Build artifact'
    Show-ArtifactSummary -Path $exePath

    if ($Portable) {
        Write-Step 'Packaging portable zip with portable.flag'
        $stageDir = Join-Path $OutputRoot "portable-stage-$Version"
        if (Test-Path -LiteralPath $stageDir) {
            Remove-Item -LiteralPath $stageDir -Recurse -Force
        }
        New-Item -ItemType Directory -Force -Path $stageDir | Out-Null

        Copy-Item -LiteralPath $exePath -Destination (Join-Path $stageDir 'nanoclick-go.exe') -Force
        New-Item -ItemType File -Path (Join-Path $stageDir 'portable.flag') -Force | Out-Null

        foreach ($doc in @('README.md', 'LICENSE')) {
            $docPath = Join-Path $RepoRoot $doc
            if (Test-Path -LiteralPath $docPath) {
                Copy-Item -LiteralPath $docPath -Destination (Join-Path $stageDir $doc) -Force
            }
        }

        $zipName = "nanoclick-go-v$Version-windows-amd64-portable.zip"
        $zipPath = Join-Path $OutputRoot $zipName
        if (Test-Path -LiteralPath $zipPath) {
            Remove-Item -LiteralPath $zipPath -Force
        }

        Compress-Archive -Path (Join-Path $stageDir '*') -DestinationPath $zipPath -CompressionLevel Optimal -Force
        Remove-Item -LiteralPath $stageDir -Recurse -Force

        Show-ArtifactSummary -Path $zipPath
    }

    Write-Host "`nBuild completed successfully." -ForegroundColor Green
}
finally {
    Pop-Location
}
