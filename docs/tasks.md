# Implementation tracker

This ledger owns progress. The [plan](implementation-plan.md) defines the acceptance checks. Do not update a second percentage manually.

- `[ ]` open, `[x]` verified. For active or blocked work keep the box open and set **Current** below. Only one active task at a time.
- Append a verification row per check. Include a test name, exact command, observed result and evidence location. A pass needs real output. If a regression reopens a task, untick it, link a bug and preserve earlier evidence.
- Close a phase when its three tasks pass and all blocking defects are closed. Progress equals verified boxes divided by 30. Record milestone dates in memory.md.
- At session end update Current, bugs and the handoff. If the plan changes, keep IDs stable and adjust the denominator.

**Current** · Ready · P01.1 · Generate a deterministic mixed corpus.

## P00 · Foundation and reproducible setup

- [x] P00.1 · Inspect existing files and pin the toolchain
- [x] P00.2 · Bootstrap local infrastructure
- [x] P00.3 · Establish the verification loop

## P01 · Offline crawl and page identity

- [ ] P01.1 · Generate a deterministic mixed corpus
- [ ] P01.2 · Normalize and parse
- [ ] P01.3 · Run a bounded local crawl

## P02 · General web crawling and fair scheduling

- [ ] P02.1 · Enforce public URL policy
- [ ] P02.2 · Schedule across hosts
- [ ] P02.3 · Expose job controls

## P03 · Streaming ingestion and two search engines

- [ ] P03.1 · Deliver documents through Kafka
- [ ] P03.2 · Implement Go full-text search
- [ ] P03.3 · Connect OpenSearch and the query API

## P04 · Dashboard, visualization and replay

- [ ] P04.1 · Build the crawl form and monitor
- [ ] P04.2 · Visualize discovery and search
- [ ] P04.3 · Record and replay

## P05 · Incremental crawling and five strategies

- [ ] P05.1 · Implement conditional refresh
- [ ] P05.2 · Add strategy selection
- [ ] P05.3 · Schedule repeat visits

## P06 · Site analysis and interactive PageRank

- [ ] P06.1 · Build the site report
- [ ] P06.2 · Compute rank over a snapshot
- [ ] P06.3 · Build the rank simulator

## P07 · Recovery and backpressure

- [ ] P07.1 · Recover worker leases
- [ ] P07.2 · Bound backlog and slow intake
- [ ] P07.3 · Exercise failure paths

## P08 · Observability and controlled benchmarks

- [ ] P08.1 · Instrument the pipeline
- [ ] P08.2 · Scale the fixture generator
- [ ] P08.3 · Measure the local system

## P09 · Release and interview handoff

- [ ] P09.1 · Automate verification
- [ ] P09.2 · Prepare the five-minute demo
- [ ] P09.3 · Close the release

## Verification history

| Date | Task | Exact command or reproduction | Observed result | Evidence path or revision | Verdict |
|---|---|---|---|---|---|
| 2026-12-30 | P00.1 | `git status --short --branch` after initial docs commit | Clean main, 15 documents, no existing manifests | `a8dc200` | PASS |
| 2026-12-30 | P00.1 | `go version`, `node --version`, `npm.cmd --version`, `docker compose version` | Go 1.26.12 windows/amd64, Node v24.24.0, npm 11.21.3, Compose v5.0.2 | [Setup](../README.md) | PASS |
| 2026-12-30 | P00.1 | `go test ./... -v` | TestHealth passed, HTTP 200 and minimal JSON | [Health test](../cmd/api/main_test.go) | PASS |
| 2026-12-30 | P00.1 | `go vet ./...` and `go build -o .tools/api.exe ./cmd/api` | Both exited 0 | [API](../cmd/api/main.go) | PASS |
| 2026-12-30 | P00.1 | `npm.cmd --prefix ui ci --no-fund` | 96 packages installed from lockfile, 0 vulnerabilities reported | [Lockfile](../ui/package-lock.json) | PASS |
| 2026-12-30 | P00.1 | `npm.cmd --prefix ui run test` | Empty index view test passed | [UI test](../ui/src/App.test.tsx) | PASS |
| 2026-12-30 | P00.1 | `npm.cmd --prefix ui run build` | TypeScript passed, Vite produced HTML, CSS and JS in ui/dist | [Build script](../ui/package.json) | PASS |
| 2026-12-30 | P00.1 | Open Search in Chrome at 1440×900 and 390×844. Check Diagnostics with API stopped, then started. | No horizontal overflow. Mobile menu opened. Check reported unavailable, then responding. | [Run locally](../README.md#run-locally) | PASS |
| 2026-12-30 | P00.1 | `go test -race ./...` on Windows | CGO disabled, no C compiler on PATH | [Setup](../README.md#verify) | SKIPPED |
| 2026-12-30 | P00.1 | `docker run --rm --network none --mount "type=bind,src=$PWD\cmd,dst=/src/cmd,readonly" --mount "type=bind,src=$PWD\go.mod,dst=/src/go.mod,readonly" -w /src golang:1.26.12-bookworm go test -race ./...` | Linux race test passed in 1.012s | [Health test](../cmd/api/main_test.go) | PASS |
| 2026-12-30 | P00.1 | `docker compose config --quiet` | No compose.yaml until P00.2 | [P00.2](implementation-plan.md#p002--bootstrap-local-infrastructure) | SKIPPED |
| 2026-12-30 | P00.2 | `docker compose config --quiet` and `docker compose --profile search --profile monitoring config --quiet` | Exit 0 for both. All five services specify health checks, image digests and loopback bindings | [Compose](../compose.yaml) | PASS |
| 2026-12-30 | P00.2 | `go run ./cmd/setup` twice and `go test -count=1 -v ./internal/local` | Setup retained credentials and rejected malformed files. Windows ACL regression reproduced and fixed | [BUG-001](bugs.md#closed-defects) | PASS |
| 2026-12-30 | P00.2 | `docker compose --profile search --profile monitoring up -d --wait` then `docker compose --profile search --profile monitoring ps` | All five healthy. Ports 15432, 16379, 19092, 19200 and 19090 bound to 127.0.0.1 | [Services](../README.md#infrastructure) | PASS |
| 2026-12-30 | P00.2 | `./scripts/test-migrations.ps1` | Empty DB applied=2 then applied=0. TestMigrationSafety passed for populated upgrade, constraint, history, rollback and concurrent runs. No test database remained | [Integration test](../migrations/migrate_test.go) | PASS |
| 2026-12-30 | P00.2 | `go run ./cmd/migrate up` twice, stop and restart Compose, repeat | applied=2, applied=0, applied=0 after restart. One Default live collection remained | [Migrations](../migrations) | PASS |
| 2026-12-30 | P00.2 | `go test -v ./cmd/api` and `./scripts/test-api.ps1` against the running API | Both routes passed GET and HEAD. Invalid query 400, missing or invalid token 401, mismatched origin 403, unknown route 404, wrong method 405. Unit test verified unconfigured 503 | [API tests](../cmd/api/control_test.go) | PASS |
| 2026-12-30 | P00.2 | `Get-Content -Raw scripts/test-kafka.sh \| docker compose exec -T kafka bash -s` | Configured user accepted, invalid credentials rejected | [Kafka check](../scripts/test-kafka.sh) | PASS |
| 2026-12-30 | P00.2 | From service containers, request PostgreSQL over TCP without a password, Redis PING without AUTH and HTTPS GET / on OpenSearch without credentials | Password required, NOAUTH, HTTP 401. The khooj role lacks superuser, createdb and createrole. Generated secret values absent from Compose logs | [Configuration](../compose.yaml) | PASS |
| 2026-12-30 | P00.2 | `go mod verify`, `go test -count=1 ./...`, `go vet ./...`, `go build ./...` and `go test -race ./...` in Linux for the race check | Modules verified. All commands exited 0. Disposable DB test executed separately on Windows | [Go modules](../go.mod) | PASS |
| 2026-12-30 | P00.2 | `npm.cmd --prefix ui run test` and `npm.cmd --prefix ui run build`, then check Chrome at 1440 and 390 px | 1 test passed, production build succeeded, diagnostics showed offline and recovery via Vite | [UI](../ui/src) | PASS |
| 2026-12-30 | P00.2 | `npm.cmd --prefix ui audit --audit-level=low` and `go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...` | No findings reported for the checked dependency sets. Container OS packages were outside these scans | [Dependencies](../go.sum) | PASS |
| 2026-12-30 | P00.3 | `./scripts/test-api.ps1` before and after failure tests | GET and HEAD passed for health, live, ready and control/check. Verified JSON, empty HEAD bodies, no-store, request IDs, 400, 401, 403, 404 and 405 responses | [Live checks](../scripts/test-api.ps1) | PASS |
| 2026-12-30 | P00.3 | `./scripts/test-recovery.ps1 -IncludeOptional` with each core service stopped separately | During each outage live=200 and ready=503 with the exact stopped service. After each restart live=200 and ready=200 | [Failure drill](../scripts/test-recovery.ps1) | PASS |
| 2026-12-30 | P00.3 | Same drill with all three core services stopped together | live=200, ready=503 with `{"status":"degraded","unavailable":["postgres","redis","kafka"]}`. After recovery ready=200 with `{"status":"ready","unavailable":[]}` | [Failure drill](../scripts/test-recovery.ps1) | PASS |
| 2026-12-30 | P00.3 | Same drill with OpenSearch and Prometheus stopped separately | Liveness and readiness stayed at 200 while each was stopped. Both regained Compose health | [Failure drill](../scripts/test-recovery.ps1) | PASS |
| 2026-12-30 | P00.3 | `npm.cmd --prefix ui audit --audit-level=low` and `go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...` | No known vulnerabilities reported in these checks. No container OS scan | [Go dependencies](../go.mod) and [npm lock](../ui/package-lock.json) | PASS |
| 2026-12-30 | P00.3 | `./scripts/verify.ps1 -Integration` on Windows with Docker Desktop | Formatting, both Compose configurations, module verification, vet, Go tests and build, offline Linux race tests, five UI tests and production build passed | [Verification script](../scripts/verify.ps1) | PASS |
| 2026-12-30 | P00.3 | Same script, live integration stage | All four routes passed. Incorrect database, Redis and Kafka credentials failed readiness checks. Kafka accepted valid credentials. Disposable migrations applied 2 then 0 and TestMigrationSafety passed | [Health tests](../internal/health/monitor_test.go) and [database tests](../migrations/migrate_test.go) | PASS |
| 2026-12-30 | P00.3 | `go test -count=1 ./...` including TestProbeContract, TestRouteGuards, TestTimeoutAndRecovery and TestConcurrentChecksShareResult | Failed probes timed out, recovered, and shared one refresh across 20 readers. Rejected route inputs did not invoke probes. Missing controls produced 503 | [Route tests](../cmd/api/probes_test.go) and [monitor tests](../internal/health/monitor_test.go) | PASS |
| 2026-12-30 | P00.3 | Native WSL2 execution of `pwsh -NoProfile -File ./scripts/verify.ps1` | No development distribution installed. Linux race coverage ran in Docker | [WSL2 instructions](../README.md#linux-or-wsl2) | SKIPPED |
| 2026-12-30 | P00.3 | Open Chrome at 1440×900 with the API stopped, start API, open Diagnostics at 390×844, stop Redis, restore Redis, check again, then stop API | Offline → ready → Redis unavailable → all four checks ready → offline. No page errors or horizontal overflow | [Diagnostics](../ui/src/features/Diagnostics.tsx) | PASS |
