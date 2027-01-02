# Technical architecture

## Runtime choices

These are proposed compatibility families. P00 records exact supported patch versions, dependency locks and container digests after local tests. An existing manifest takes precedence until an explicit upgrade is tested. The planning archive does not install these components.

| Component | Proposed baseline | Responsibility |
|---|---|---|
| Go | 1.26.x target | HTTP API, bounded worker pools, fixture generator, BM25 |
| UI | Node 24 LTS, React 19, TypeScript 5.9, Vite 7 | Typed views, client routing and tests |
| Docker Compose | v2, Linux containers via WSL2 on Windows | Local services and persistent volumes |
| PostgreSQL | 17.x | Authoritative state and outbox |
| Redis | 7.4.x | Shared politeness and ready-host scheduling |
| Apache Kafka | 4.x, one KRaft broker | Decouple ingest and index writes |
| OpenSearch | 3.x, single node | Second full-text implementation |
| Monitoring profile | Prometheus 3, Grafana 12, Loki 3, Jaeger 2, OpenTelemetry Go SDK 1.x | Metrics, logs and traces |

P00.1 verified Go 1.26.12, Node 24.24.0, npm 11.21.3, React 19.3.1, TypeScript 5.9.3 and Vite 7.3.8. P00.2 tested Docker Engine 29.2.0 with Compose v5.0.2 and [digest-pinned images](../compose.yaml) for PostgreSQL 17.12, Redis 7.4.12, Kafka 4.2.0, OpenSearch 3 and Prometheus 3.17.0. The monitoring profile starts Prometheus with a self-scrape target. Application instrumentation and additional observability services belong to P08.1. See the [local setup](../README.md) and [verification history](tasks.md#verification-history).

Serial startup on a 16 GB developer laptop is preferable to swapping. Start with five workers and one active crawl. Run OpenSearch separately from heavy monitoring if necessary. Use one local disk volume for immutable bodies and separate volumes per index. A single laptop cannot demonstrate host-level high availability.

## Health checks

The Go API keeps liveness independent of the data plane. Readiness uses pgx for the initial schema and live collection check, go-redis for authenticated PING and franz-go for authenticated Kafka metadata. Only the configured loopback listener is accepted for Kafka connections. A missing local control token also degrades readiness. Neither optional profile gates core operation. The UI polls both endpoints and presents only known check names. See the [HTTP contract](api.md#process-health) and [failure drill](../scripts/test-recovery.ps1).

## Isolated fixture server

The [fixture Compose project](../compose.fixture.yaml) uses a read-only container with no network interface beyond loopback, no published ports, no mounted credentials and no Linux capabilities. Inside it the server binds to `127.0.0.1:8787`. The verifier connects only to that numeric address. It selects virtual hosts from generated URLs, disables ambient proxy routing and never follows redirects. An HTTP caller cannot change the preset, seed or network destination. The [fixture graph](benchmarks.md#fixture-manifests) is independent of the live API and its dependencies.

## Single-worker fixture crawl

The [worker](../cmd/worker/main.go) runs the generated fixture handler directly in memory. The [traversal](../internal/crawl/crawl.go) restricts requests, redirects and discovered links to the generated manifest and checks each returned status, body digest and redirect location. No page request uses DNS, a socket or proxy settings. The only service dependency is local PostgreSQL. The standalone fixture server remains independently testable.

Seed order is stable after deduplication. A single FIFO queue records each URL at its first eligible depth. The worker reserves one slot before each distinct request, including redirects and errors. A redirect destination enters the same queue at the next depth. Cycles and repeated targets consume no additional slots. At the exact cap, `page_limit` takes precedence over `frontier_empty`. Every alias retains its own outgoing links. See the [snapshot transaction](DATABASE_SCHEMA.md#installed-schema). The Redis permits, leases and Kafka outbox described below belong to later phases.

## Proposed repository layout

```text
AGENTS.md  CLAUDE.md  GEMINI.md
compose.yaml  .env.example  go.mod  go.sum
cmd/
  api/  worker/  relay/  indexer/  migrate/  fixture/  bench/
internal/
  policy/  urlkey/  fetch/  parser/  crawl/  scheduler/  frontier/
  leases/  recovery/  pressure/  recrawl/  outbox/  events/
  fixture/  index/  search/  audit/  rank/  storage/  telemetry/
ui/
  src/
    features/  components/  api/  styles/
migrations/  tests/integration/  tests/bench/
deploy/observability/  scripts/  docs/  reports/
data/    # generated, ignored
```

Keep entry points thin. The API embeds the scheduler initially. Run one or more worker processes from the same binary. Indexers use one binary with an engine flag and separate consumer groups. Reuse the Go index through a local query interface hosted by its owning process. Avoid concurrent writers to a snapshot directory.

## Data flow

```mermaid
flowchart TD
    UI["Dashboard"] --> API["Control and search API"]
    API --> DB[("PostgreSQL")]
    API --> S["Scheduler"]
    S --> R[("Redis host timers")]
    S --> W["Worker pool"]
    W --> P["Fetch policy and parser"]
    P --> B[("Local bodies")]
    P --> DB
    DB --> O["Outbox relay"]
    O --> K["Kafka"]
    K --> G["Go BM25 index"]
    K --> OS["OpenSearch"]
    API --> G
    API --> OS
    DB --> E["Event stream"]
    E --> UI
```

1. Validate job configuration. Persist seeds and queued tasks in a transaction. A URL enters the frontier once per job.
2. Select an eligible host from Redis. Reserve work under a PostgreSQL job-row lock and issue a timed lease. A shared host permit is required immediately before every HTTP call. A failed permit defers the work with its existing reservation.
3. Apply policy, parse bounded HTML and compute hashes. Write compressed bytes to a temporary file, sync and atomically rename by body digest before referencing it. Garbage-collect unreferenced files only after a grace period.
4. Check the lease token, then commit the fetch, links, discovered tasks, current document state, timeline and outbox in one transaction. A failed commit leaves work reclaimable.
5. Publish the outbox reference, then mark it sent. Consumers update their indexes before committing offsets. Idempotency handles redelivery. Use a compacted local snapshot and replay changes after restart. Rebuild from current document rows if offsets expire.
6. Stream bounded event batches over SSE. Store replay timing separately from actual fetch timestamps. A replay client reads saved events only.

## Local access and crawler policy

Bind browser access to loopback. Serve UI and API on one origin, proxy via Vite in development. Check Host and Origin on mutations, require a random local bearer token for controls, and keep it in memory. Fetch the event stream with an authorization header. Do not put tokens in URLs. Keep infrastructure ports private. No public admin mode or third-party logins.

Only the public fetch adapter can access the web. Allow HTTP and HTTPS on standard ports. Reject credentials and nonpublic, special-use, link-local, private and metadata addresses in IPv4 and IPv6, including mapped addresses. Resolve all answers, reject mixed results and dial only an approved address with the original TLS server name. Recheck every redirect, disable automatic redirect following and limit hops to five. Reject ambient proxies and cookies. Apply network egress controls as defense in depth. Never pass page content to a shell or execute scripts.

Use an identifiable user agent. Fetch and cache robots policies per origin with bounded freshness. Apply destination checks to robots redirects too. On disallow, skip. On 404 for robots, proceed only if otherwise allowed. Defer on unreachable policies, 429 or server errors. Conservatively stop on 401/403. Respect Retry-After, site terms and explicit restrictions. Honor noindex and nofollow. Limit total request time to 10 seconds and decompressed HTML to 5 MiB. Skip binary content. Keep public tests opt-in and small.

The fixture adapter resolves only internal manifest identifiers in a separate network without internet egress. A URL, redirect or request parameter cannot switch a live worker into fixture mode. Review [RFC 9309](https://www.rfc-editor.org/rfc/rfc9309) and [OWASP SSRF prevention](https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html) during P02.

## Frontier and pressure

Seed-first scheduling gives each eligible root an initial turn. Cycle among ready hostnames, then select a URL inside that host by strategy. BFS and DFS are host-local with concurrent workers. Global strict traversal order is only a single-worker fixture assertion. Break ties by stable discovery sequence. Every tenth selection on a host serves the oldest eligible task to prevent starvation. Limit queued discoveries to 20 times the page budget and 500 links per page. Record truncation. Configure a per-host page ceiling separately.

Begin with a 30-second renewable lease and heartbeat every 10 seconds. Retry transient failures up to three times after the first attempt with bounded exponential backoff and jitter. Do not retry permanent policy denials. Stop claiming when Redis or the database is unavailable. Restore Redis timers conservatively from durable host deadlines before resuming.

For the initial controller use pending outbox rows plus the largest enabled consumer-group lag. Sample every five seconds. At 500 outstanding use half the requested workers, at 1,000 use one, at 2,000 pause claims. Scale thresholds down in the 100-page failure fixture. Resume after three readings under 250 and add one worker per interval. Pause immediately below the disk reserve. If lag cannot be read, surface degraded status and cap intake using pending durable delivery receipts. Test thresholds before tuning. A user pause always wins.

## Retrieval and link analysis

Use UTF-8 normalized terms, case folding, token positions and document lengths. Keep short terms such as Go. Begin with BM25 k1=1.2 and b=0.75. For a term present in df of N documents, use log(1 + (N − df + 0.5)/(df + 0.5)) times tf × (k1 + 1)/(tf + k1 × (1 − b + b × length/averageLength)). Sum over query terms. Return zero hits for an empty corpus. Break ties by document ID. Escape snippets.

For PageRank, keep only eligible internal snapshot edges and collapse duplicate text aliases. Initialize each of N nodes to 1/N. At each step distribute (1−d)/N plus d times incoming weighted mass and d times total dangling mass divided by N. Defaults are d=0.85, L1 residual below 1e-6 or 100 iterations. Empty graphs have no ranks. Label a capped run as unconverged. For optional blending, normalize each signal by its positive maximum across the same candidates, treat zero maxima as zero, and use 80% BM25 plus 20% PageRank. Keep default ordering pure BM25.
