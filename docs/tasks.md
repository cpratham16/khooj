# Implementation tracker

This ledger owns progress. The [plan](implementation-plan.md) defines the acceptance checks. Do not update a second percentage manually.

- `[ ]` open, `[x]` verified. For active or blocked work keep the box open and set **Current** below. Only one active task at a time.
- Append a verification row per check. Include a test name, exact command, observed result and evidence location. A pass needs real output. If a regression reopens a task, untick it, link a bug and preserve earlier evidence.
- Close a phase when its three tasks pass and all blocking defects are closed. Progress equals verified boxes divided by 30. Record milestone dates in memory.md.
- At session end update Current, bugs and the handoff. If the plan changes, keep IDs stable and adjust the denominator.

**Current** · Ready · P00.2 · Bootstrap local infrastructure.

## P00 · Foundation and reproducible setup

- [x] P00.1 · Inspect existing files and pin the toolchain
- [ ] P00.2 · Bootstrap local infrastructure
- [ ] P00.3 · Establish the verification loop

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
