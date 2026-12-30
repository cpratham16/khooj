# Khooj

Khooj is a local web crawler and keyword search project. The first build includes a Go health endpoint and a React dashboard with an empty search view and a working API connection check. Crawling and indexing are planned in [the implementation plan](docs/implementation-plan.md).

## Run locally

Use Go 1.26.12, Node 24.24.0 and npm 11.21.3. The API currently uses only the Go standard library. The UI dependencies are locked in [ui/package-lock.json](ui/package-lock.json). No database or containers are required for the first build.

From the repository root, start the API in one terminal.

```sh
go run ./cmd/api
```

In a second terminal, install the UI dependencies and start Vite.

```sh
npm --prefix ui ci
npm --prefix ui run dev
```

Open [the dashboard](http://127.0.0.1:5173) and choose **Diagnostics → Check connection**. The dev server forwards the request to [the local health endpoint](http://127.0.0.1:8080/api/v1/health). Stop each process with Ctrl+C.

On Windows, use `npm.cmd` if PowerShell blocks `npm.ps1`. If you have the portable toolchains in this checkout's ignored `.tools` folder, run this in each PowerShell terminal first.

```powershell
$env:Path = "$PWD\.tools\go\bin;$PWD\.tools\node-v24.24.0-win-x64;$env:Path"
```

## Verify

```sh
go test ./...
go vet ./...
go build ./cmd/api
npm --prefix ui run test
npm --prefix ui run build
```

Run `go test -race ./...` on Linux with a C compiler. See [verification history](docs/tasks.md#verification-history) for results and [the project guide](docs/README.md) for design documents.
