# HTTP and event contracts · proposed v1

Use same-origin JSON under /api/v1. Require local bearer authorization for controls and private job data. Health probes return minimal status. Time is UTC ISO 8601, durations are milliseconds, sizes are bytes. UUIDs are strings. Examples are illustrative. Use an Idempotency-Key header on create, clone and refresh. Repeated identical input returns the original job. Different input with the same key returns 409.

## Process health

Health probes are read-only and require no bearer token.

| Route | HTTP | Example response |
|---|---|---|
| `GET /api/v1/live` or legacy `GET /api/v1/health` | 200 | `{"status":"ok"}` |
| `GET /api/v1/ready` | 200 | `{"status":"ready","unavailable":[]}` |
| `GET /api/v1/ready` with a failed dependency | 503 | `{"status":"degraded","unavailable":["redis"]}` |

Liveness only checks that the HTTP process can respond. Readiness checks the initialized PostgreSQL database, Redis PING and Kafka metadata using local credentials. It also requires a configured control token. Failures are listed in stable order as a subset of `postgres`, `redis`, `kafka`, `controls`. No raw dependency error text is returned. Concurrent requests share one snapshot for one second, with a two-second deadline for parallel checks. The optional search and monitoring profiles have independent Compose health checks.

## Local control check

`GET /api/v1/control/check` verifies the bearer token and returns HTTP 200 with `{"authorized":true}`. The server reads `secrets/control_token` at startup. Send it only as `Authorization: Bearer <token>`. Never put it in query strings, UI build variables, logs or browser storage. Missing setup returns 503 on this route. Malformed credential files prevent startup.

All four implemented routes accept GET and HEAD. The API accepts only `127.0.0.1:8080` and the Vite proxy host `127.0.0.1:5173`. A supplied Origin must match the HTTP host and port. Responses include `Cache-Control: no-store` and a generated `X-Request-ID`. HEAD has no body. Requests with query parameters return 400, missing or invalid credentials on the protected route return 401, and rejected hosts or origins return 403. Unknown paths return 404 and unsupported methods return 405.

The remaining job, search and event contracts are planned.

## Synthetic HTTP origins

P01.1 adds no route to the control API. The [separate fixture server](architecture.md#isolated-fixture-server) accepts GET and HEAD on exact paths from the generated manifest for four virtual hosts, `fruit.khooj.test`, `wildlife.khooj.test`, `go.khooj.test` and `java.khooj.test`. Unknown hosts return 403, unlisted paths return 404, unsupported methods return 405 and query parameters return 400. Redirect locations come only from the generated graph. The CLI emits the manifest locally. Job submission and fixture selection through the dashboard are still planned.

The [offline worker](../README.md#run-a-bounded-offline-crawl) is a local CLI only. It writes a JSON summary after a successful transaction. It accepts preset and root identifiers, with no URL input. The four HTTP routes above are unchanged.

## Create a mixed job

POST /api/v1/jobs → 201. This is a payload example, not permission to crawl these sites. Recheck policy for each origin.

```json
{
  "name": "Across the web",
  "mode": "live",
  "seeds": [
    "https://en.wikipedia.org/wiki/Fruit",
    "https://en.wikipedia.org/wiki/Animal",
    "https://go.dev/doc/",
    "https://docs.oracle.com/en/java/"
  ],
  "scope": "open_web",
  "strategy": "bfs",
  "maxPages": 100,
  "maxDepth": 3,
  "concurrency": 5,
  "hostIntervalMs": 1000,
  "engines": ["go", "opensearch"]
}
```

Four URLs can share three hosts. Schedule roots before descendants while respecting host pacing. For fixtures send mode fixture and fixtureId instead of public seeds. Only a configured isolated fixture runner accepts this. Replay is a read path, never a create mode.

| Input | Constraint |
|---|---|
| seeds | 1–50 unique allowed addresses after validation, count ≤ maxPages |
| scope | open_web or seed_hosts. The latter permits only exact seed hostnames. |
| strategy | bfs, dfs, priority, focused or random. focused needs focusTerms. random stores randomSeed. |
| maxPages / maxDepth | 1–10,000 in the default local profile / 0–20. Depth zero visits seeds only. Raise the cap only in a separately configured fixture profile. |
| concurrency / hostIntervalMs | 1–20 workers / at least 1,000 ms for public hosts. Effective limits may be stricter. |
| engines | go required, opensearch optional. Disabled engines never contribute to backpressure. |

## Routes

| Method and path relative to /api/v1 | Success contract |
|---|---|
| GET /jobs | 200 · items, nextCursor, newest first |
| GET /jobs/{id} | 200 · status, settings, counts, stopReason, effectiveWorkers, pressureReason and per-engine freshness |
| POST /jobs/{id}/pause, /resume, /cancel | 202 · requested state. Each action is a separate suffix on the job path. |
| PATCH /jobs/{id} | 200 · maxPages and concurrency for future claims. Reject a cap below reserved. |
| POST /jobs/{id}/clone | 201 · new ID with validated overrides, including replacement seeds |
| POST /jobs/{id}/refresh | 201 · child job, same collection and validators |
| PUT /jobs/{id}/schedule | 200 · enabled, minSeconds, maxSeconds, nextRun. Disabled initially. |
| GET /jobs/{id}/events | 200 · SSE, optional Last-Event-ID for recovery |
| GET /jobs/{id}/replay?after=0 | 200 · ordered event page, nextSeq and elapsed times. No job mutation. |
| GET /jobs/{id}/graph | 200 · nodes, edges, sampled, totalNodes, nextCursor |
| GET /jobs/{id}/audit | 200 · per-host denominators, counts, examples and unchecked targets |
| POST /jobs/{id}/ranks | 202 · runId from snapshot and damping in [0,1) |
| GET /ranks/{runId} | 200 · residual, convergence, scores and graph digest |
| GET /search?q=mango&engine=go&limit=10 | 200 · total, tookMs, indexedThrough, items, nextCursor. Optional jobId, host and rankRunId. |
| POST /collections/{id}/reindex | 202 · rebuild ID, no outbound HTTP, source is current stored content |

A search item includes documentId, title, url, plain-text snippet, matched ranges, score and optional component scores. Limit 1–50. A missing query is 422. Unavailable selected engine returns 503 without silently switching engines.

## State machine

```mermaid
stateDiagram-v2
    [*] --> queued
    queued --> running
    running --> pausing
    pausing --> paused
    paused --> running
    running --> draining
    draining --> completed
    running --> failed
    running --> cancelled
    paused --> cancelled
    queued --> cancelled
    pausing --> cancelled
    draining --> cancelled
```

Pausing prevents new claims. Paused means current leases have finished or expired. Pressure is an independent scheduling condition. Draining allows only already reserved work. Completed means fetching settled, with reason page_limit or frontier_empty. Index readiness is tracked separately. Cancellation invalidates leases and keeps accepted documents. A terminal job can be cloned, never resumed.

## Counters and errors

Example status during a crawl. The result count can be lower than the number of fetched pages.

```json
{
  "state": "running",
  "maxPages": 100,
  "reserved": 40,
  "inFlight": 3,
  "retryWaiting": 1,
  "settled": 36,
  "fetchedHtml": 32,
  "unchanged304": 1,
  "failed": 3,
  "uniqueContent": 28,
  "indexed": {"go": 27, "opensearch": 25}
}
```

Each reserved URL belongs to exactly one of inFlight, retryWaiting or settled. Count policy skips before reservation separately. A released reservation awaiting a retry remains charged. HTTP attempt count is separate.

Error envelope example for 422. Also support 400 malformed, 401 missing credentials, 403 forbidden, 404 absent, 409 state conflict, 429 throttled and 503 unavailable. Return a request ID without raw internal error text.

```json
{"code":"invalid_seed","field":"seeds[1]","message":"Enter a complete HTTP or HTTPS address.","retryable":false}
```

## Event delivery

Use topic crawl.documents.v1 keyed by documentId. Include eventId, jobId, documentId, version, operation (upsert/delete), contentRef for upserts, schemaVersion and occurredAt. Send trace context in headers. Keep HTML out of messages. The go-v1 and opensearch-v1 groups consume independently. After bounded retries send failures to crawl.documents.dlq.v1 with reason and original ID. Replay only after fixing the cause.

UI events use job-local increasing seq values and elapsedMs. Types include job.state, url.discovered, fetch.started, fetch.finished, document.indexed and pressure.changed. Reconnect from the last sequence, ignore repeats and reload a snapshot on a gap. Keep long recordings paginated. Add optional fields compatibly. Breaking Kafka or HTTP changes require a new version and migration tests.
