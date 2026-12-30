# PowerShell 7. Start the local API first. Only send the bearer token to loopback.
$ErrorActionPreference = 'Stop'
$base = 'http://127.0.0.1:8080/api/v1'
$token = [IO.File]::ReadAllText((Resolve-Path 'secrets/control_token').Path)
$auth = @{ Authorization = "Bearer $token" }
function Test-KhoojResponse($path, $method, $headers, $status, $expected) {
    $response = Invoke-WebRequest -Uri "$base/$path" -Method $method -Headers $headers -NoProxy -MaximumRedirection 0 -TimeoutSec 5 -SkipHttpErrorCheck
    $body = [string]$response.Content
    if ($response.StatusCode -ne $status -or !$response.Headers['X-Request-ID'] -or
        $response.Headers['Cache-Control'] -notcontains 'no-store' -or $body.Contains($token)) {
        throw "Unexpected HTTP response for $method $path"
    }
    if ($status -ge 400) {
        if (($body | ConvertFrom-Json).code -cne $expected) { throw "Unexpected error code for $path" }
    } elseif ($body -cne $expected) { throw "Unexpected body for $path" }
    Write-Output "$method $path $status $expected"
}
Test-KhoojResponse health GET @{} 200 '{"status":"ok"}'
Test-KhoojResponse health HEAD @{} 200 ''
Test-KhoojResponse health POST @{} 405 method_not_allowed
Test-KhoojResponse control/check GET @{} 401 unauthorized
Test-KhoojResponse control/check GET @{ Authorization = 'Bearer invalid' } 401 unauthorized
Test-KhoojResponse control/check GET ($auth + @{ Origin = 'https://other.invalid' }) 403 forbidden
Test-KhoojResponse 'control/check?token=invalid' GET @{} 400 invalid_query
Test-KhoojResponse control/check GET $auth 200 '{"authorized":true}'
Test-KhoojResponse control/check HEAD $auth 200 ''
Test-KhoojResponse unknown GET @{} 404 not_found
