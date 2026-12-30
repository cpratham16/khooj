# Requires a running local API and a dedicated, healthy development stack.
# Each stopped service is restarted even if the HTTP assertion fails.
param([switch]$IncludeOptional)
$ErrorActionPreference = 'Stop'
$compose = @('compose', '--profile', 'search', '--profile', 'monitoring')
$core = @('postgres','redis','kafka')
$services = $core
if ($IncludeOptional) { $services += 'prometheus','opensearch' }

function Test-KhoojProbes([string[]]$missing = @()) {
    $expected = '{"status":"ready","unavailable":[]}'
    $status = 200
    if ($missing.Count) {
        $expected = [ordered]@{ status='degraded'; unavailable=$missing } | ConvertTo-Json -Compress
        $status = 503
    }
    $base = 'http://127.0.0.1:8080/api/v1'
    $options = @{ NoProxy=$true; MaximumRedirection=0; TimeoutSec=5; SkipHttpErrorCheck=$true }
    $until = [DateTime]::UtcNow.AddSeconds(25)
    do {
        $live = Invoke-WebRequest "$base/live" @options
        if ($live.StatusCode -ne 200 -or $live.Content -cne '{"status":"ok"}') { throw 'Liveness failed' }
        $ready = Invoke-WebRequest "$base/ready" @options
        if ($ready.StatusCode -eq $status -and $ready.Content.TrimEnd() -ceq $expected) {
            Write-Output "live=200 ready=$status $expected"
            return
        }
        Start-Sleep -Milliseconds 500
    } while ([DateTime]::UtcNow -lt $until)
    throw "Expected readiness $status $expected, got HTTP $($ready.StatusCode)"
}

function Test-KhoojOutage([string[]]$names) {
    Write-Output "Stopping $names"
    try {
        docker @compose stop @names
        if ($LASTEXITCODE -ne 0) { throw "Could not stop $names" }
        $running = docker @compose ps --status running --services
        if ($LASTEXITCODE -ne 0) { throw 'Could not verify service state' }
        foreach ($name in $names) {
            if ($running -contains $name) { throw "$name is still running" }
        }
        # Let the previous one-second readiness snapshot expire.
        Start-Sleep -Milliseconds 1200
        Test-KhoojProbes -missing @($names | Where-Object { $_ -in $core })
    } finally {
        docker @compose start --wait --wait-timeout 240 @names
        if ($LASTEXITCODE -ne 0) { throw "Unable to restore $names" }
    }
    Write-Output "Recovered $names"
    Test-KhoojProbes
}

$healthy = docker @compose ps --format '{{.Service}} {{.Health}}'
if ($LASTEXITCODE -ne 0) { throw 'Could not inspect the Compose stack' }
foreach ($name in $services) {
    if ($healthy -notcontains "$name healthy") { throw "Start $name and wait for health before testing" }
}
Test-KhoojProbes
foreach ($name in $services) { Test-KhoojOutage -names $name }
Test-KhoojOutage -names $core
