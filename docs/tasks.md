# Implementation tracker

This ledger owns progress. The [plan](implementation-plan.md) defines the acceptance checks. Do not update a second percentage manually.

- `[ ]` open, `[x]` verified. For active or blocked work keep the box open and set **Current** below. Only one active task at a time.
- Append a verification row per check. Include a test name, exact command, observed result and evidence location. A pass needs real output. If a regression reopens a task, untick it, link a bug and preserve earlier evidence.
- Close a phase when its three tasks pass and all blocking defects are closed. Progress equals verified boxes divided by 30. Record milestone dates in memory.md.
- At session end update Current, bugs and the handoff. If the plan changes, keep IDs stable and adjust the denominator.

**Current** · Ready · P01.3 · Run a bounded local crawl.

## P00 · Foundation and reproducible setup

- [x] P00.1 · Inspect existing files and pin the toolchain
- [x] P00.2 · Bootstrap local infrastructure
- [x] P00.3 · Establish the verification loop

## P01 · Offline crawl and page identity

- [x] P01.1 · Generate a deterministic mixed corpus
- [x] P01.2 · Normalize and parse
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
| 2027-01-01 | P01.1 | `npm.cmd --prefix ui audit --audit-level=low` and `go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...` | No findings from either advisory check. No container OS scan | [Go modules](../go.mod) and [UI dependencies](../ui/package-lock.json) | PASS |
| 2027-01-02 | P01.1 | `./scripts/test-fixtures.ps1` with Docker network mode none | Two v1 seed-42 manifests per preset matched the pinned digests. Verified all 440 GET and HEAD responses, including the four roots of each preset. Demo returned 200 successful pages, 200 groups and 2,000 links. Edge returned 17 successful pages, 16 groups, 40 links, two redirects and one 404 | [Manifest checksums](benchmarks.md#fixture-manifests) and [verification script](../scripts/test-fixtures.ps1) | PASS |
| 2027-01-02 | P01.1 | Compare the saved JSON from January 1 and 2 byte for byte, then traverse the outgoing links from each root separately | Both pairs identical. Each root reached its whole dataset. Each host served 50 demo URLs and 5 edge URLs. Target 19 had exactly three incoming links | [Fixture contract](benchmarks.md#fixture-manifests) | PASS |
| 2027-01-02 | P01.1 | In the isolated project run `/fixture verify` without a server, verify with seed 43 against seed 42, then stop and restart each preset and verify with seed 42 | Missing server and mismatched bodies rejected. After restart all responses and both digests matched the originals | [Fixture verifier](../internal/fixture/http.go) | PASS |
| 2027-01-02 | P01.1 | `./scripts/verify.ps1` | Go formatting, module integrity, vet, builds, unit tests, Linux race tests, all Compose configurations, five UI tests and production build passed. Tests cover invalid hosts, methods, paths, query parameters, unexpected redirects, cancellation and DNS isolation | [HTTP tests](../internal/fixture/http_test.go) and [generator tests](../internal/fixture/corpus_test.go) | PASS |
| 2027-01-02 | P01.1 | `./scripts/test-api.ps1` before and after recovery on port 8080, `go test -count=1 -v -run '^TestBadCredentials$' ./internal/health` with KHOOJ_TEST_SERVICES=1, and `./scripts/test-migrations.ps1` | All four routes passed status, body and header checks. Invalid origins, queries, methods and credentials were rejected. Kafka authentication passed. Migrations applied 2 then 0. No test databases remained and no generated credential values appeared in the inspected service logs | [API checks](../scripts/test-api.ps1) and [integration tests](../migrations/migrate_test.go) | PASS |
| 2027-01-02 | P01.1 | `./scripts/test-recovery.ps1 -IncludeOptional` with a temporary Prometheus port mapping of 127.0.0.1:19190 to 9090 because 19090 was occupied | Liveness stayed 200. Readiness returned 503 for each core outage and all three together with the exact unavailable names. Both optional outages kept readiness at 200. All recovered to 200 without restarting the API | [Recovery drill](../scripts/test-recovery.ps1) | PASS |
| 2027-01-02 | P01.1 | `git push origin fd170fa:refs/heads/main` then `git ls-remote origin refs/heads/main` | Remote main matched fd170fab0ba51e06498ea3bfc199847257efe5c2 | [GitHub commit](https://github.com/cpratham16/khooj/commit/fd170fab0ba51e06498ea3bfc199847257efe5c2) | PASS |
| 2027-01-02 | P01.2 | `go test ./internal/parser ./internal/urlkey` before implementation and again while adding boundary cases | Initially missing Parse and Normalize. Later TestResolve lost an explicit empty query on a fragment and TestLimits found an oversized Unicode sample. Both fixed and retested | [Closed defects](bugs.md#closed-defects) | FAIL → PASS |
| 2027-01-02 | P01.2 | `go test -count=1 -v -cover ./internal/parser ./internal/urlkey` | Parser 97.8% and URL keys 93.1% statement coverage. Verified ports, path case, escapes, query order, tracking keys, self-links, invalid references, unsafe bases, robots flags, UTF-8, 5 MiB and 500-anchor boundaries, empty text and equal hashes with unequal text | [Parser](../internal/parser/parser_test.go) and [URL tests](../internal/urlkey/urlkey_test.go) | PASS |
| 2027-01-02 | P01.2 | TestFixtureIdentity in the same run, v1 seed 42 | Demo 200 URLs, 200 HTML, 200 groups, 2,000 links. Edge 20 URLs, 17 HTML, 16 groups, 40 links, two redirects and one 404. Every normalized variant, raw digest, visible text, metadata and ordered edge matched. Aliases 4 and 8 retained links to 5 and 9 | [Fixture comparison](../internal/parser/fixture_test.go) | PASS |
| 2027-01-02 | P01.2 | `./scripts/test-fixtures.ps1`, then for each isolated preset run `/fixture verify` without a server, with seed 43 against seed 42, and with seed 42 before and after a stop and start | Both manifest pairs matched pinned checksums. All 440 GET and HEAD checks passed. Both presets rejected missing servers and mismatched bodies. All responses and digests matched again after restart | [Pinned outputs](benchmarks.md#fixture-manifests) and [HTTP verifier](../internal/fixture/http.go) | PASS |
| 2027-01-02 | P01.2 | `go mod tidy`, `go mod verify`, `npm.cmd --prefix ui audit --audit-level=low` and `go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...` | Modules verified. Both advisory checks returned zero findings. No container OS scan or public network crawl | [Go modules](../go.mod) and [UI dependencies](../ui/package-lock.json) | PASS |
| 2027-01-02 | P01.2 | `./scripts/verify.ps1` | Formatting, three Compose configurations, module integrity, vet, Go tests, builds, offline Linux race tests, all five UI tests and production build passed | [Verification script](../scripts/verify.ps1) | PASS |
| 2027-01-02 | P01.2 | `./scripts/test-api.ps1` on 8080 before and after recovery, `go test -count=1 -v -run '^TestBadCredentials$' ./internal/health` with KHOOJ_TEST_SERVICES=1, `./scripts/test-migrations.ps1` and `Get-Content -Raw scripts/test-kafka.sh` piped to `docker compose exec -T kafka bash -s` | 56 HTTP checks passed across both passes. Verified status, headers, bodies, unauthorized requests, wrong origins, invalid methods and queries across the four routes. Bad credentials rejected. Migrations applied 2 then 0. Zero disposable databases left, only Default live collection. No generated credentials found in inspected logs | [API checks](../scripts/test-api.ps1) and [migration safety](../migrations/migrate_test.go) | PASS |
| 2027-01-02 | P01.2 | `./scripts/test-recovery.ps1 -IncludeOptional` with temporary Prometheus binding 127.0.0.1:19190 because 19090 was occupied | Liveness 200 throughout. Readiness 503 with correct names for PostgreSQL, Redis and Kafka alone and together. Readiness 200 during Prometheus and OpenSearch outages. All recovered to 200 without API restart. Stopped the test stack and retained volumes | [Recovery checks](../scripts/test-recovery.ps1) | PASS |
