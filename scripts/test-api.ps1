# PowerShell 7. Start the local API first. Only send the bearer token to loopback.
$ErrorActionPreference = 'Stop'
$base = 'http://127.0.0.1:8080/api/v1'
$token = [IO.File]::ReadAllText((Resolve-Path 'secrets/control_token').Path)
$auth = @{ Authorization = "Bearer $token" }
function Test-KhoojResponse($path, $method, $headers, $status, $expected) {
    $response = Invoke-WebRequest -Uri "$base/$path" -Method $method -Headers $headers -NoProxy -MaximumRedirection 0 -TimeoutSec 5 -SkipHttpErrorCheck
    $body = ([string]$response.Content).TrimEnd()
    if ($response.StatusCode -ne $status -or !$response.Headers['X-Request-ID'] -or
        $response.Headers['Cache-Control'] -notcontains 'no-store' -or $body.Contains($token) -or
        $response.Headers['X-Content-Type-Options'] -notcontains 'nosniff' -or
        $response.Headers['Content-Type'] -notcontains 'application/json' -or
        $response.Headers['Access-Control-Allow-Origin']) {
        throw "Unexpected HTTP response for $method $path"
    }
    if ($status -ge 400) {
        if (($body | ConvertFrom-Json).code -cne $expected) { throw "Unexpected error code for $path" }
    } elseif ($body -cne $expected) { throw "Unexpected body for $path" }
    Write-Output "$method $path $status $expected"
}
Test-KhoojResponse health GET @{} 200 '{"status":"ok"}'
Test-KhoojResponse health HEAD @{} 200 ''
Test-KhoojResponse live GET @{} 200 '{"status":"ok"}'
Test-KhoojResponse live HEAD @{} 200 ''
Test-KhoojResponse ready GET @{} 200 '{"status":"ready","unavailable":[]}'
Test-KhoojResponse ready HEAD @{} 200 ''
foreach ($route in 'health','live','ready','control/check') {
    Test-KhoojResponse $route POST @{} 405 method_not_allowed
    Test-KhoojResponse $route OPTIONS @{} 405 method_not_allowed
    Test-KhoojResponse $route GET @{ Origin = 'https://other.invalid' } 403 forbidden
    Test-KhoojResponse ($route + '?token=invalid') GET @{} 400 invalid_query
}
Test-KhoojResponse control/check GET @{} 401 unauthorized
Test-KhoojResponse control/check GET @{ Authorization = 'Bearer invalid' } 401 unauthorized
Test-KhoojResponse control/check GET ($auth + @{ Origin = 'https://other.invalid' }) 403 forbidden
Test-KhoojResponse control/check GET $auth 200 '{"authorized":true}'
Test-KhoojResponse control/check HEAD $auth 200 ''
Test-KhoojResponse unknown GET @{} 404 not_found
