# Khooj

Khooj is a local web crawler and keyword search project. A single Go worker crawls two synthetic datasets offline and stores the results in PostgreSQL and local gzip files. The Go API and React dashboard expose service health. Public crawling, job controls and indexing are planned in [the implementation plan](docs/implementation-plan.md).

## Offline fixtures

Use PowerShell 7 at the repository root with Docker Desktop running Linux containers. The fixture project runs independently of the dashboard and database.

```powershell
./scripts/test-fixtures.ps1
```

The script builds a fixture image and runs each preset in a separate loopback-only container. It compares two seed-42 manifests byte for byte, verifies GET and HEAD for every URL, saves `demo.json` and `edge.json` under an ignored `reports/fixtures-*` directory, then removes its test containers. The first build needs the Go 1.26.12 Bookworm base image. The generator uses only the standard library.

| Preset | URLs | Successful HTML responses | Distinct text groups | HTML links |
|---|---:|---:|---:|---:|
| `demo` | 200 | 200 | 200 | 2,000 |
| `edge` | 20 | 17 | 16 | 40 |

Run the URL and HTML tests from the repository root with Go 1.26.12. The first run downloads the pinned modules. The tests pass HTTP requests directly to the fixture handler, so they need neither Docker nor public DNS.

```powershell
go test -count=1 -v ./internal/urlkey ./internal/parser
```

Look for the two totals from [TestFixtureIdentity](internal/parser/fixture_test.go). It compares every source, HTML link, title, description and normalized body against the seed-42 expectations. The edge fixture's two identical documents retain their different links. The URL keys here identify pages only. They do not enable public fetching.

To inspect one preset, use the same preset and seed in all three commands. The environment settings select the server and its health check. The manifest and verification commands accept explicit flags.

```powershell
$env:KHOOJ_PRESET = 'edge'
$env:KHOOJ_SEED = '42'
docker compose -f compose.fixture.yaml up -d --build --wait
docker compose -f compose.fixture.yaml exec -T fixture /fixture manifest -preset edge -seed 42
docker compose -f compose.fixture.yaml exec -T fixture /fixture verify -preset edge -seed 42
docker compose -f compose.fixture.yaml down
```

For a manifest alone, run `go run ./cmd/fixture manifest -preset demo -seed 42`. The command writes compact JSON to stdout and the SHA-256 digest to stderr. See [fixture expectations](docs/benchmarks.md#fixture-manifests) for the graph, response classes and versioned checksums.

## Run locally

Use Go 1.26.12, Node 24.24.0 and npm 11.21.3. The dashboard and process health check can run independently of Docker. For the infrastructure use Docker Engine 28+ with Linux containers and Docker Compose. See [Docker's loopback publishing notes](https://docs.docker.com/engine/network/port-publishing/).

On Windows, use `npm.cmd` if PowerShell blocks `npm.ps1`. If you have portable toolchains in the ignored `.tools` folder, run this in each PowerShell terminal first.

```powershell
$env:Path = "$PWD\.tools\go\bin;$PWD\.tools\node-v24.24.0-win-x64;$env:Path"
```

### Infrastructure

Run these commands from the repository root. Setup creates independent credentials in the ignored `secrets/` folder. Rerunning setup keeps existing values. Keep the folder private and retain it alongside the named volumes. A replacement password file cannot reset a password already stored in a database.

```sh
go run ./cmd/setup
docker compose config --quiet
docker compose up -d --wait postgres redis kafka
go run ./cmd/migrate up
```

A fresh database prints `applied=3`. Upgrading from P01.2 prints `applied=1`. Running the migration command again prints `applied=0`. See [database details](docs/DATABASE_SCHEMA.md#installed-schema).

| Service | Host port on 127.0.0.1 | Access |
|---|---|---|
| PostgreSQL | 15432 | Database and role `khooj`, SCRAM using `secrets/database_password` |
| Redis | 16379 | `secrets/redis_password` |
| Kafka | 19092 | SASL/PLAIN over local plaintext, user `khooj`, `secrets/kafka_password` |
| OpenSearch | 19200 | Optional `search` profile, HTTPS with local demo certificates, admin password formed from `Kj9!` followed by `secrets/search_password` contents |
| Prometheus | 19090 | Optional `monitoring` profile, unauthenticated local metrics, self-scrape only |

Start optional services individually with `docker compose --profile search up -d --wait opensearch` or `docker compose --profile monitoring up -d --wait prometheus`. These settings assume a trusted development machine. Do not forward the ports. The OpenSearch health check accepts the image's demo certificate inside the container. See [OpenSearch's demo configuration](https://docs.opensearch.org/latest/security/configuration/demo-configuration/).

Stop all services with `docker compose --profile search --profile monitoring stop`. This retains the data volumes.

### Run a bounded offline crawl

After setup and migration, keep PostgreSQL running. The fixture command needs no other services. It runs the generated HTTP handler in memory and accepts only the four fixture root names. It never issues a page request to an external server.

```sh
go run ./cmd/worker fixture -preset demo -roots fruit -max-pages 1
go run ./cmd/worker fixture -preset demo -max-pages 100
go run ./cmd/worker fixture -preset demo -max-pages 200
go run ./cmd/worker fixture -preset edge -roots java,fruit,go,wildlife -max-pages 100
```

Defaults are `-preset demo -seed 42 -roots fruit,wildlife,go,java -max-pages 100 -max-depth 3`. Supply a comma-separated list without spaces. The first occurrence of each root sets its position. Duplicates increment `duplicateSeeds`. The cap must cover every distinct root and be between 1 and 10,000. Depth ranges from 0 (roots only) to 20.

The worker prints one JSON summary after committing a new job. Look for `page_limit` on the three demo runs. Edge returns `frontier_empty` with 20 settled URLs, 17 HTML pages, 16 distinct texts, 40 links, two redirects and one 404. Index counts stay at zero. Keep the ignored `data/fixtures/` objects with the PostgreSQL volume. See [crawl expectations](docs/benchmarks.md#bounded-crawl-checks) and [storage rules](docs/DATABASE_SCHEMA.md#installed-schema).

### Dashboard and API

From the repository root, start the API in one terminal.

```sh
go run ./cmd/api
```

In a second terminal, install the UI dependencies and start Vite.

```sh
npm --prefix ui ci
npm --prefix ui run dev
```

Open [the dashboard](http://127.0.0.1:5173). The status strip checks [liveness](http://127.0.0.1:8080/api/v1/live) and [readiness](http://127.0.0.1:8080/api/v1/ready) through Vite. Choose **Diagnostics → Check connection** to refresh immediately. The dashboard also checks automatically every ten seconds. Stop each process with Ctrl+C.

The [protected control check](docs/api.md#local-control-check) requires setup before API startup. Restart the API after generating credentials.

## Verify

Run the following from the repository root after installing UI dependencies. The default script checks Go formatting, both Compose configurations, module integrity, vet, tests, builds and the Go race detector. It leaves running services alone.

### Windows

Use PowerShell 7 with Docker Desktop running Linux containers. The script runs the race detector in the Go 1.26.12 Bookworm image with networking disabled and read-only source and module mounts. Docker needs access to download the image on the first run.

```powershell
./scripts/verify.ps1
```

### Linux or WSL2

Use a Linux checkout with Linux Go, Node, npm, PowerShell 7, a C compiler, cgo enabled and Docker Compose available in that environment. For WSL2 enable Docker Desktop integration. Avoid running overlapping stacks on the same loopback ports.

```sh
npm --prefix ui ci
pwsh -NoProfile -File ./scripts/verify.ps1
```

### Live verification and recovery

Start the dedicated local stack, migrate it and run the API as above. From a second terminal, choose the check you need. The recovery modes intentionally stop services in the current Compose project. Only use them when no other work relies on this stack.

```powershell
# Live API, credential checks, disposable database and Kafka authentication
pwsh -NoProfile -File ./scripts/verify.ps1 -Integration

# Also stop and restore each core service and all three together
pwsh -NoProfile -File ./scripts/verify.ps1 -Recovery

# Include the two optional services
docker compose --profile search --profile monitoring up -d --wait
pwsh -NoProfile -File ./scripts/verify.ps1 -Recovery -IncludeOptional
```

During an outage, liveness must stay at 200. A required service outage returns readiness 503 with the affected names. Both probes return 200 after recovery. Optional services are checked using Compose health and do not gate the core API. See the [probe contract](docs/api.md#process-health).

### Individual checks

```sh
go test ./...
go vet ./...
go build ./...
npm --prefix ui run test
npm --prefix ui run build
```

With the core services and API running, use PowerShell 7 from the repository root.

```powershell
./scripts/test-api.ps1
./scripts/test-migrations.ps1
Get-Content -Raw scripts/test-kafka.sh | docker compose exec -T kafka bash -s
```

The migration script creates and removes its own uniquely named test database. It checks the first install, rerun, upgrades, drift rejection, rollback, concurrent writers, six persisted fixture crawls and recovery from storage and database errors. Run `go test -race ./...` on Linux with a C compiler. See [verification history](docs/tasks.md#verification-history) for results and [the project guide](docs/README.md) for design documents.
