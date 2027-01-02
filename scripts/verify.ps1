# Run with PowerShell 7 on Windows or Linux. No services are stopped by default.
# -Recovery requires a dedicated running stack. It also runs the integration tests.
[CmdletBinding()]
param([switch]$Integration, [switch]$Recovery, [switch]$IncludeOptional)
$ErrorActionPreference = 'Stop'
if ($IncludeOptional -and !$Recovery) { throw 'Use -IncludeOptional with -Recovery' }

function Invoke-KhoojCheck {
    param([string]$Tool, [Parameter(ValueFromRemainingArguments)] [string[]]$Arguments)
    Write-Output "Running $Tool $Arguments"
    & $Tool @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Tool failed with exit code $LASTEXITCODE" }
}

Push-Location (Split-Path $PSScriptRoot)
try {
    $unformatted = gofmt -l cmd internal migrations
    if ($LASTEXITCODE -ne 0 -or $unformatted) { throw "Check Go formatting in $unformatted" }
    Invoke-KhoojCheck docker compose config --quiet
    Invoke-KhoojCheck docker compose -f compose.fixture.yaml config --quiet
    Invoke-KhoojCheck docker compose --profile search --profile monitoring config --quiet
    Invoke-KhoojCheck go mod verify
    Invoke-KhoojCheck go vet ./...
    Invoke-KhoojCheck go test -count=1 ./...
    Invoke-KhoojCheck go build ./...

    if ($IsWindows) {
        # Mount only source and cached modules. No credentials or network are needed.
        $cache = go env GOMODCACHE
        if ($LASTEXITCODE -ne 0 -or !$cache) { throw 'Cannot locate the Go module cache' }
        $mounts = foreach ($path in 'cmd','internal','migrations','go.mod','go.sum') {
            '--mount'
            "type=bind,src=$(Join-Path $PWD $path),dst=/src/$path,readonly"
        }
        $mounts += '--mount',"type=bind,src=$cache,dst=/go/pkg/mod,readonly"
        docker run --rm --network none @mounts -w /src golang:1.26.12-bookworm go test -race ./...
        if ($LASTEXITCODE -ne 0) { throw 'Linux race checks failed' }
    } else {
        Invoke-KhoojCheck go test -race ./...
    }
    $npm = if ($IsWindows) { 'npm.cmd' } else { 'npm' }
    Invoke-KhoojCheck $npm --prefix ui run test
    Invoke-KhoojCheck $npm --prefix ui run build
    if ($Integration -or $Recovery) {
        & "$PSScriptRoot/test-api.ps1"
        $oldSetting = $env:KHOOJ_TEST_SERVICES
        try {
            $env:KHOOJ_TEST_SERVICES = '1'
            Invoke-KhoojCheck go test -count=1 -run '^TestBadCredentials$' ./internal/health
        } finally {
            $env:KHOOJ_TEST_SERVICES = $oldSetting
        }
        & "$PSScriptRoot/test-migrations.ps1"
        Get-Content -Raw "$PSScriptRoot/test-kafka.sh" | docker compose exec -T kafka bash -s
        if ($LASTEXITCODE -ne 0) { throw 'Kafka authentication check failed' }
    }
    if ($Recovery) { & "$PSScriptRoot/test-recovery.ps1" -IncludeOptional:$IncludeOptional }
    Write-Output 'Khooj verification passed'
} finally {
    Pop-Location
}
