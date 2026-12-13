<#
.SYNOPSIS
    Runs full local verification checks for NanoClick Go on Windows.

.DESCRIPTION
    Executes Go tests, go vet, TypeScript type checking, frontend unit tests,
    frontend production build, and wails3 doctor. Exits non-zero if any
    check fails.

.PARAMETER Race
    Enable Go race detector during go test.

.PARAMETER SkipDoctor
    Skip running wails3 doctor.
#>
[CmdletBinding()]
param(
    [switch]$Race,
    [switch]$SkipDoctor
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$FrontendDir = Join-Path $RepoRoot 'frontend'
$Results = [System.Collections.Generic.List[object]]::new()

function Invoke-Check {
    param(
        [string]$Name,
        [string]$WorkingDirectory,
        [scriptblock]$Action
    )
    Write-Host "`n==> [$Name]" -ForegroundColor Cyan
    $sw = [System.Diagnostics.Stopwatch]::StartNew()
    $status = 'PASS'
    $detail = ''

    Push-Location $WorkingDirectory
    try {
        & $Action
        if ($LASTEXITCODE -ne 0) {
            $status = 'FAIL'
            $detail = "Exit code $LASTEXITCODE"
        }
    }
    catch {
        $status = 'FAIL'
        $detail = $_.Exception.Message
    }
    finally {
        Pop-Location
        $sw.Stop()
    }

    $color = if ($status -eq 'PASS') { 'Green' } else { 'Red' }
    Write-Host ("    {0} ({1:N1}s){2}" -f $status, $sw.Elapsed.TotalSeconds, $(if ($detail) { " - $detail" } else { '' })) -ForegroundColor $color

    $Results.Add([PSCustomObject]@{
        Check    = $Name
        Status   = $status
        Duration = ('{0:N1}s' -f $sw.Elapsed.TotalSeconds)
        Detail   = $detail
    })
}

$hasBun = [bool](Get-Command 'bun' -ErrorAction SilentlyContinue)
$hasWails = [bool](Get-Command 'wails3' -ErrorAction SilentlyContinue)

Invoke-Check -Name 'go test ./...' -WorkingDirectory $RepoRoot -Action {
    if ($Race) {
        & go test -race ./...
    }
    else {
        & go test ./...
    }
}

Invoke-Check -Name 'go vet ./...' -WorkingDirectory $RepoRoot -Action {
    & go vet ./...
}

if (Test-Path -LiteralPath $FrontendDir) {
    Invoke-Check -Name 'frontend tsc --noEmit' -WorkingDirectory $FrontendDir -Action {
        if ($hasBun) {
            & bunx tsc --noEmit
        }
        else {
            & npx tsc --noEmit
        }
    }

    Invoke-Check -Name 'frontend tests' -WorkingDirectory $FrontendDir -Action {
        if ($hasBun) {
            & bun test
        }
        else {
            & npm test
        }
    }

    Invoke-Check -Name 'frontend build' -WorkingDirectory $FrontendDir -Action {
        if ($hasBun) {
            & bun run build
        }
        else {
            & npm run build
        }
    }
}
else {
    Write-Host "`nFrontend directory not found at $FrontendDir; skipping frontend checks." -ForegroundColor Yellow
}

if (-not $SkipDoctor) {
    Invoke-Check -Name 'wails3 doctor' -WorkingDirectory $RepoRoot -Action {
        if (-not $hasWails) {
            throw 'wails3 was not found on PATH. Install with: go install github.com/wailsapp/wails/v3/cmd/wails3@latest'
        }
        & wails3 doctor
    }
}

Write-Host "`n================ Verification Summary ================" -ForegroundColor Cyan
$Results | Format-Table -AutoSize

$failed = @($Results | Where-Object { $_.Status -ne 'PASS' })
if ($failed.Count -gt 0) {
    Write-Host ("{0} check(s) failed." -f $failed.Count) -ForegroundColor Red
    exit 1
}

Write-Host 'All verification checks passed.' -ForegroundColor Green
exit 0
