$ErrorActionPreference = 'Stop'
$previousDatabase = $env:KHOOJ_TEST_DATABASE
$database = 'khooj_test_' + [guid]::NewGuid().ToString('N')
docker compose exec -T postgres createdb -U postgres -O khooj $database
if ($LASTEXITCODE -ne 0) { throw 'Could not create disposable database' }
try {
    foreach ($expected in @('applied=3', 'applied=0')) {
        $actual = go run ./cmd/migrate up -database $database
        if ($LASTEXITCODE -ne 0 -or $actual -cne $expected) { throw "Expected $expected, got $actual" }
        Write-Output $actual
    }
    $env:KHOOJ_TEST_DATABASE = $database
    go test -count=1 -v ./migrations -run '^TestMigrationSafety$'
    if ($LASTEXITCODE -ne 0) { throw 'Migration safety checks failed' }
    go test -count=1 -v ./internal/crawl -run '^TestPersistFixture$'
    if ($LASTEXITCODE -ne 0) { throw 'Fixture persistence checks failed' }
} finally {
    $env:KHOOJ_TEST_DATABASE = $previousDatabase
    docker compose exec -T postgres dropdb -U postgres $database
    if ($LASTEXITCODE -ne 0) { throw "Failed to clean up disposable database $database" }
}
