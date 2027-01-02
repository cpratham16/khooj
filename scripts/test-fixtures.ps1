# PowerShell 7. The isolated test project has no IP interface beyond loopback.
$ErrorActionPreference = 'Stop'
$oldPreset = $env:KHOOJ_PRESET
$oldSeed = $env:KHOOJ_SEED
$compose = @('compose', '-f', 'compose.fixture.yaml', '-p', "khooj-fixture-check-$PID")
$report = New-Item -ItemType Directory -Force -Path "reports/fixtures-$(Get-Date -Format yyyyMMdd-HHmmss)-$PID"
$expected = @{
    demo = @{ pages = 200; groups = 200; links = 2000; hash = '03247a044a6edde6b77a1913d152a3789ba757c1771f6b22f25ed64efb06c196' }
    edge = @{ pages = 20; groups = 16; links = 40; hash = '8166b701d712339d5b770d4920efa4ebf0621f876431e6a731c34e1931236d38' }
}
try {
    $env:KHOOJ_SEED = '42'
    docker @compose build fixture
    if ($LASTEXITCODE -ne 0) { throw 'Fixture build failed' }
    foreach ($preset in 'demo','edge') {
        $env:KHOOJ_PRESET = $preset
        docker @compose up -d --wait --wait-timeout 120 fixture
        if ($LASTEXITCODE -ne 0) { throw "Fixture failed to start for $preset" }
        $id = docker @compose ps -q fixture
        if (!$id -or (docker inspect --format '{{.HostConfig.NetworkMode}}' $id) -ne 'none') {
            throw 'Fixture network is not isolated'
        }
        $first = $null
        foreach ($trial in 1,2) {
            $json = docker @compose exec -T fixture /fixture manifest -preset $preset -seed 42
            if ($LASTEXITCODE -ne 0) { throw 'Manifest generation failed' }
            if ($trial -eq 1) { $first = $json }
            elseif (![string]::Equals($first, $json, [StringComparison]::Ordinal)) { throw "Manifest changed for $preset" }
        }
        $manifest = $first | ConvertFrom-Json
        $want = $expected[$preset]
        $groups = @($manifest.pages | Where-Object status -eq 200 | Group-Object contentGroup).Count
        $links = ($manifest.pages | ForEach-Object { $_.links.Count } | Measure-Object -Sum).Sum
        if ($manifest.pages.Count -ne $want.pages -or $manifest.roots.Count -ne 4 -or
            $groups -ne $want.groups -or $links -ne $want.links -or $manifest.version -cne 'v1' -or
            $manifest.preset -cne $preset -or $manifest.seed -ne 42) { throw "Wrong dataset for $preset" }
        $file = Join-Path $report.FullName "$preset.json"
        [IO.File]::WriteAllText($file, $first, [Text.UTF8Encoding]::new($false))
        $hash = (Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash.ToLowerInvariant()
        if ($hash -cne $want.hash) { throw "Unexpected v1 digest for $preset" }
        $result = docker @compose exec -T fixture /fixture verify -preset $preset -seed 42
        if ($LASTEXITCODE -ne 0 -or !$result.EndsWith("sha256=$hash")) { throw "HTTP verification failed for $preset" }
        Write-Output "$result pages=$($want.pages) groups=$groups links=$links roots=4 network=none"
    }
    Write-Output "Manifests saved in $($report.FullName)"
} finally {
    docker @compose down
    $env:KHOOJ_PRESET = $oldPreset
    $env:KHOOJ_SEED = $oldSeed
    if ($LASTEXITCODE -ne 0) { throw 'Fixture project cleanup failed' }
}
