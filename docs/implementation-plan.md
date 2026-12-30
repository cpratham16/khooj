# Khooj implementation plan

**Planning baseline · 29 December 2026 · Local portfolio project · ₹0 hosting**

Build a general web crawler and two keyword search engines. One job can start with fruit, wildlife, Go and Java pages together. A visitor searches the locally indexed corpus and gets ranked links, titles and snippets. The system never needs an AI service.

## Start here

1. In the project root, inspect existing files and read the agent rules. The full package includes a docs directory, the task ledger and design references. This plan also works on its own.
2. Start with P00.1. Work in phase order, one testable change per task. All application tasks start open. Planned paths and commands below are targets, not evidence of working software.
3. For each task, write the acceptance test or concrete reproduction first. Implement the smallest change that passes it. Run the relevant regression checks, then record command, observed result and evidence in tasks.md. Record remaining issues in bugs.md and the next action in memory.md.
4. Advance when all three exit checks for the phase pass and blocking defects are resolved. Mark skipped checks explicitly. When requirements change, update the plan, task ledger and affected contracts together.

## Milestones and decisions

| Milestone | Completion criterion |
|---|---|
| First crawl · P01 | Repeatable offline graph, exact cap and duplicate detection |
| Working MVP · P04 | General multi-seed crawling, two searchable indexes, live UI and replay |
| Feature complete · P07 | Refresh, strategies, audit, PageRank, crash recovery and backpressure |
| Portfolio release · P09 | Traceable, measured, offline demo with reproducible setup |

The normal run uses local Docker Compose, Go workers, PostgreSQL, Redis, Kafka, a Go BM25 index, optional OpenSearch and React with TypeScript. Both engines must pass the MVP checks. A lightweight run can omit OpenSearch afterward. Use optional monitoring profiles on a 16 GB laptop. No paid deployment, chatbot, RAG, vectors, Kubernetes or browser automation for crawling.

| Requested item | Delivery |
|---|---|
| 1 · Incremental crawl | P05.1 and P05.3 |
| 2 · Strategy selector | P05.2 |
| 3 · Site analysis | P06.1 |
| 4 · Visual PageRank | P06.2 and P06.3 |
| 6 · Fault tolerance | P03.1 and P07 |
| 7 · Backpressure | P07.2 |
| 12 · Fixture benchmarks | P01.1 and P08.2–3 |
| 13 · Observability | P08.1 |
| 14 · Exclusions | Apply the scope limits above throughout |

## Operating assumptions

- A seed is a complete HTTP(S) URL. A bare word like “fruit” belongs in search or the optional focus field. The app must explain this distinction. No topic is required for a normal job.
- Open web follows eligible external links. Seed hosts only is an explicit restriction. Respect robots rules, permission and host cooldowns. Use controlled fixtures for all load tests.
- A page cap counts distinct normalized page URLs admitted to fetching, including failed and unchanged attempts. A retry reuses its slot. Report discovered, fetched, unique content and indexed counts separately. No guarantee of 100 results from 100 slots.
- Use 100 or 200 pages for demos. Aim for 10,000 synthetic pages locally if resources allow. Record actual verified scale. No million-page requirement.
- A completed crawl can still have pending index work. Keep search available, label freshness, and let the user replay or reindex without contacting source websites.

## Proposed verification commands

From the repository root after the corresponding components exist. P00 establishes these conventions. Install dependencies only from reviewed manifests. Use a disposable database for integration tests.

```sh
docker compose config --quiet
docker compose up -d postgres redis kafka
go run ./cmd/migrate up
go test ./...
go vet ./...
go test -race ./...
npm --prefix ui ci
npm --prefix ui run test
npm --prefix ui run build
docker compose --profile search --profile monitoring up -d
```

Use the lighter core profile for development. Start both optional profiles together only if resource measurements allow. Run race tests under Linux or WSL2 with a C compiler. Do not delete volumes to recover from a failing test.

## P00 · Foundation and reproducible setup

**Outcome** — A fresh checkout boots an empty, local-only dashboard and a healthy API.

**Requires** none  
**Primary paths** `cmd/api, ui, compose.yaml, migrations, .env.example`

### P00.1 · Inspect existing files and pin the toolchain

Reconcile any Go module and UI lockfile before scaffolding. Add a buildable Go entry point, typed React shell, ignore data and secrets, commit lockfiles and document tested versions.

**Exit check** — Record Go, Node, npm and Compose versions plus a clean UI build and one passing Go health test.

### P00.2 · Bootstrap local infrastructure

Define core PostgreSQL, Redis and Kafka services with named volumes, loopback ports, health checks and separate search and monitoring profiles. Provide an idempotent migration runner and local control token.

**Exit check** — Validate Compose config and run migrations twice against an empty test database. Second run applies zero changes.

### P00.3 · Establish the verification loop

Expose liveness and readiness, add a dashboard status strip and wire formatting, vet, race tests, UI tests and builds into a local verification script. Return a useful readiness reason on dependency loss.

**Exit check** — Stop a test dependency and capture degraded readiness, successful liveness and recovery. Document the Windows/WSL2 commands.

## P01 · Offline crawl and page identity

**Outcome** — A repeatable mini-web makes the first demo independent of internet availability.

**Requires** P00  
**Primary paths** `cmd/fixture, internal/{fixture,urlkey,parser,crawl}`

### P01.1 · Generate a deterministic mixed corpus

Serve four interconnected topic roots in an isolated fixture network. Start with a clean 200-page preset and a 20-page edge-case preset. Emit expected URLs, content groups, edges and status codes from a seeded manifest.

**Exit check** — Same seed and generator version produce the same manifest digest twice. Verify all four roots are reachable without external DNS.

### P01.2 · Normalize and parse

Resolve relative links, honor safe base references, normalize URLs conservatively, extract visible text, title, description and edges. Hash normalized URLs separately from extracted text. Keep outgoing edges of duplicate content.

**Exit check** — Table tests cover fragments, ports, tracking parameters, case-sensitive paths, meaningful queries, loops and identical text under two URLs.

### P01.3 · Run a bounded local crawl

Start with a single Go worker and a FIFO queue. Validate limits and depth, visit all seeds before descendants, persist a job, fetch records and compressed documents. Reject public input until P02 is complete.

**Exit check** — Run the clean fixture at caps 1, 100 and 200 with appropriate seed counts. Check exact counts, zero external calls, and a smaller reachable graph ending with frontier_empty.

## P02 · General web crawling and fair scheduling

**Outcome** — A single job can mix unrelated sites without allowing a prolific site to take over.

**Requires** P01  
**Primary paths** `internal/{policy,fetch,scheduler}, cmd/worker`

### P02.1 · Enforce public URL policy

Centralize scheme, DNS, address, port, redirect, response-size and robots checks. Apply them to seeds, discovered links and retries. Keep fixture networking isolated. Give each denial a reason.

**Exit check** — Use mocked DNS and transports. Assert denied addresses, redirected destinations, mixed DNS answers and disallowed paths receive no page requests. Verify decompressed byte cap and robots failure handling.

### P02.2 · Schedule across hosts

Support seed-host and open-web scope, seed-first admission, per-host round robin, a shared Redis rate limiter, host cooldowns, host and discovery caps and bounded Go concurrency. Use durable atomic reservations for the global cap.

**Exit check** — On four fake origins, give one 1,000 links and one only two. Observe all eligible roots before descendants, at most one request per host per second and no overshoot with 20 workers.

### P02.3 · Expose job controls

Implement create, status, pause, resume, cancel and clone with edited seeds. Add idempotency keys, clear validation and progress counters. Apply configuration updates to future claims only.

**Exit check** — Submit the same create twice, pause while busy, drain, resume and cancel. Verify exactly one job, no new paused claims and unchanged source history after clone.

## P03 · Streaming ingestion and two search engines

**Outcome** — Search returns ranked links while workers continue to crawl.

**Requires** P02  
**Primary paths** `internal/{outbox,index,search}, cmd/{relay,indexer}, migrations`

### P03.1 · Deliver documents through Kafka

Write a durable outbox in the page transaction. Relay compact references to Kafka keyed by document identity. Give each engine its own consumer group, retry policy and dead-letter handling. Store versioned idempotent upserts.

**Exit check** — Interrupt the relay after publish before acknowledgment. Replay old and new versions out of order. Each engine must expose one latest document.

### P03.2 · Implement Go full-text search

Tokenize title and body consistently. Build term postings with frequencies, document lengths and corpus statistics. Implement BM25, deterministic tie breaks, snippet extraction and atomic disk snapshots. Keep update and deletion paths testable.

**Exit check** — Hand-check scores on a five-document fixture. Verify restart, changed term removal, empty query handling and one result per exact content group.

### P03.3 · Connect OpenSearch and the query API

Define explicit text and keyword mappings, bulk upsert by stable ID, route queries by engine, and report index freshness. Use a single local node with zero replicas. Keep Go search usable if the optional engine is offline.

**Exit check** — Search both engines for fruit, animal, Go and Java terms during a slowed crawl. Stop OpenSearch and confirm Go results still work and selection of the unavailable engine returns a clear error.

## P04 · Dashboard, visualization and replay

**Outcome** — A 100-page interview demonstration works live or from a recording.

**Requires** P03  
**Primary paths** `ui/src/features/{jobs,graph,search,replay}, internal/events`

### P04.1 · Build the crawl form and monitor

Offer 100, 200, 1,000, 10,000 and custom limits. Accept one URL per line with per-line errors. Show mode, scope, depth, worker count, remaining budget and per-host totals. Add progress and a bounded event stream.

**Exit check** — At phone and desktop widths submit mixed URLs, fix an invalid line and pause a job. Disconnect and reconnect SSE without duplicate rows.

### P04.2 · Visualize discovery and search

Draw a bounded graph with labeled states, parent edges and a detail drawer. Include an accessible table. Show ranked links, escaped snippets, selected engine, duration and freshness. Keep old results available during a new crawl.

**Exit check** — Select a graph node and match it to its stored fetch. Confirm search works before the final fetch and hostile page text is displayed inertly.

### P04.3 · Record and replay

Persist ordered events, relative times and job settings. Add pause, seek, restart and 1× to 50× playback. Use a read-only replay reducer with a prominent Recorded label.

**Exit check** — Replay the same 100-page capture twice with outbound requests disabled. Compare final counts and edges with the run and confirm zero new jobs or index writes.

## P05 · Incremental crawling and five strategies

**Outcome** — A second crawl spends work on changed content and preserves prior results.

**Requires** P04  
**Primary paths** `internal/{recrawl,frontier}, ui/src/features/jobs`

### P05.1 · Implement conditional refresh

Create a new job linked to its parent. Reuse validators only for the matching URL and representation. On 304 reuse content and outgoing edges. On 200 compare hashes before updating indexes. Treat temporary errors as unknown.

**Exit check** — Run fixture revisions with 304, unchanged 200, changed 200, missing and transient pages. Check one changed document, no lost links, and separate accounting for saved bytes and skipped indexing.

### P05.2 · Add strategy selection

Implement per-host BFS, DFS, priority, focused keyword scoring and seeded random selection behind one interface. Priority uses depth and observed inlinks. Focused requires explicit terms and remains optional. Preserve host fairness and global limits.

**Exit check** — Use one worker and a known graph to assert the first eight selections for each strategy. Repeat random selection with a fixed seed. Test ties and starvation prevention.

### P05.3 · Schedule repeat visits

Allow manual recrawl and opt-in recurring refresh with minimum and maximum intervals. Increase intervals after unchanged runs and shorten after changes. Do not launch overlapping refreshes of one collection.

**Exit check** — Advance a fake clock through unchanged, changed and disabled schedules. Restart the scheduler and verify one due job and no overlapping runs.

## P06 · Site analysis and interactive PageRank

**Outcome** — Users can inspect content quality and see why link structure affects ranking.

**Requires** P05  
**Primary paths** `internal/{audit,rank}, ui/src/features/{audit,rank}`

### P06.1 · Build the site report

Group by host. Count missing titles/descriptions, duplicates, broken targets, redirects, slow responses and depth. Show affected URLs and denominators. Separate unchecked, blocked and transient targets from confirmed broken links.

**Exit check** — Compare all counts to the edge-case manifest including a broken target with three incoming edges. Verify target count and affected-link count remain distinct.

### P06.2 · Compute rank over a snapshot

Freeze the job graph, collapse exact aliases, remove duplicate edges, redistribute dangling mass, and compute power iterations. Store parameters, residual and graph version. Keep rank optional in search and expose the score breakdown.

**Exit check** — Verify a symmetric cycle gives equal ranks, isolated nodes retain mass and permutation of input leaves scores unchanged within tolerance.

### P06.3 · Build the rank simulator

Allow play, pause, step, reset and damping adjustment. Recompute on parameter change. Display convergence, selected-node incoming contributions and text-only versus blended order. Keep experiments separate from published scores.

**Exit check** — Step twice then run to convergence on the same fixture. Match saved scores within 1e-6, test a dangling node and verify paused state is stable.

## P07 · Recovery and backpressure

**Outcome** — A worker or dependency can fail without losing accepted work or overrunning the page limit.

**Requires** P03, P05  
**Primary paths** `internal/{leases,recovery,pressure}, tests/integration`

### P07.1 · Recover worker leases

Add heartbeats, lease expiry and fencing tokens. Reclaim expired work with its original reservation. Rebuild Redis scheduling hints from durable rows. Persist retry deadlines with jitter and bounded attempts.

**Exit check** — Kill a worker after claim, restart Redis and submit the old completion late. Verify one accepted completion and no new budget slot for the retry.

### P07.2 · Bound backlog and slow intake

Track effective concurrency separately from the requested value. Combine unrelayed outbox count, enabled indexer lag and disk headroom. Throttle in steps, pause new claims at high water and recover with hysteresis.

**Exit check** — Slow an indexer and then stop Kafka. Observe throttling, zero new claims at high water, bounded queues, continued search and gradual recovery after drain.

### P07.3 · Exercise failure paths

Add a local-only fault test script for worker termination, broker outage, unavailable index, stalled storage and process restart. Never expose failure controls through a public endpoint.

**Exit check** — Archive before/after counters, recovery time, retry totals, dead letters and reconciliation query output. Confirm prior indexed pages survive every case.

## P08 · Observability and controlled benchmarks

**Outcome** — A reviewer can trace one document and reproduce performance measurements.

**Requires** P06, P07  
**Primary paths** `cmd/bench, deploy/observability, tests/bench, reports`

### P08.1 · Instrument the pipeline

Export Prometheus metrics and structured logs. Propagate OpenTelemetry context from scheduler through Kafka to indexing. Add optional Grafana, Jaeger and Loki services with bounded retention.

**Exit check** — Find a single document across fetch, parse, publish and indexing spans. Verify labels exclude URLs, query strings and job IDs, and that collection still works without telemetry.

### P08.2 · Scale the fixture generator

Add seeded controls for page count, fan-out, size, duplicates, redirects, latency, failures and timeouts. Keep a clean connected preset separate from fault presets. Record generator version and expected counts.

**Exit check** — Run 100, 200 and 1,000 pages offline. Verify reproducible manifests and compare actual counts against the expected reachable set. Validate benchmark mode rejects public destinations.

### P08.3 · Measure the local system

Run three measured trials per chosen scale after warm-up. Attempt 10,000 only after checking free disk and memory. Record throughput, lag, p50/p95/p99, peak RSS, index bytes and failure recovery. State the largest verified scale.

**Exit check** — Save raw samples, environment, commands and a summary with discrepancies. A documented lower scale is acceptable. Never substitute a configured page count for a measured result.

## P09 · Release and interview handoff

**Outcome** — Another developer can reproduce the demo from a clean checkout at zero hosting cost.

**Requires** P08  
**Primary paths** `README.md, scripts, reports, docs`

### P09.1 · Automate verification

Provide one local verification entry point for tests, migrations, Compose validation, UI builds and isolated integration tests. Optionally wrap the same script in Jenkins. Keep public crawling out of CI.

**Exit check** — Run from a fresh checkout using disposable volumes. Save exit status and list prerequisites. Check secret and generated-data exclusions.

### P09.2 · Prepare the five-minute demo

Record a clean 100-page replay. Demonstrate mixed seeds, live search, a worker recovery, the audit report and a PageRank step. Include fallback steps for low memory or no internet.

**Exit check** — Rehearse offline with a second user or clean profile. Verify recorded/live labels, successful search and that stopping services preserves data.

### P09.3 · Close the release

Review each selected feature against its acceptance evidence. Reconcile task status, unresolved bugs, measured results, limits, version pins and startup instructions.

**Exit check** — Publish only locally to the project folder. Verify every performance claim links to a report and no unresolved critical defect is hidden.

## Final rehearsal

| Time | Operator action | Evidence on screen |
|---|---|---|
| 0–1 min | Start the four-root 100-page fixture | Four host queues, budget and live badges |
| 1–2 min | Inspect a node and search for Java | Parent edge, fetch status and a result before crawl completion |
| 2–3 min | Kill one fixture worker during a slow run | Lease recovery, one accepted version and no cap overshoot |
| 3–4 min | Inspect duplicates and step PageRank | Affected URLs, changing node sizes and a score explanation |
| 4–5 min | Open a trace and replay | End-to-end timings, recorded badge and unchanged job count |

If a live dependency fails, show its degraded state, switch to recorded playback and disclose which steps are recorded. Do not silently substitute historical results for a live run.
