# Session handoff

**Last update** · 2027-01-02 · P01.2 published on main at `20dd128`. P01.3 verified locally.

**Next** · P02.1. Write policy tests with mocked DNS and transports, including redirects, mixed addresses, robots failure handling and the decompressed byte limit. Denied targets must receive zero page requests. Keep the fixture runner separate. Public input remains disabled.

The [CLI](../cmd/worker/main.go) runs the fixture HTTP handler in memory. The [single FIFO worker](../internal/crawl) validates roots, counts every distinct admission and retains links for duplicate documents. The [third migration](DATABASE_SCHEMA.md#installed-schema) is applied locally. It stores completed fixture snapshots in PostgreSQL. Keep ignored `data/fixtures/` with the database volume. The worker publishes gzip objects before committing the snapshot. Failed attempts can leave reusable files. Restart a failed crawl as a new job. HTTP job controls, mid-job resume and indexing are future work.

Use [the reproduction commands](../README.md#run-a-bounded-offline-crawl) and [expected counts](benchmarks.md#bounded-crawl-checks). The disposable database suite checked both presets at caps 1, 100 and 200 and recovered from storage and SQL failures. Two fixture jobs remain locally from reordered-root CLI tests at cap 100. Both kept java, fruit, go, wildlife after PostgreSQL restart. No public fetch or container OS scan ran.

See [verification history](tasks.md#verification-history) and [the preset contracts](benchmarks.md#fixture-manifests). The default Prometheus port 19090 was occupied, so a temporary Compose override bound that service to 127.0.0.1 on port 19190 for testing. The final API checks ran on 8080. The checked-in ports are unchanged. All Khooj test services are stopped. Retain the ignored secrets folder alongside the named volumes.

## Decisions to preserve

| Decision | Why |
|---|---|
| General multi-seed crawl by default | A fruit page, an animal page and language documentation belong in the same job. |
| Offline fixtures and replay | A short demo must be repeatable without third-party traffic. |
| Go BM25 plus OpenSearch | Implement retrieval directly and also use a standard search engine. |
| PostgreSQL durable state, Redis coordination, Kafka delivery | Recover unfinished work and isolate indexing delays. |
| Local Docker Compose, ₹0 hosting | A 16 GB Windows laptop is the primary target. No account or deployment is required. |
| 100–200 page demos and optional 10K trial | Accuracy of measured results matters more than scale. |

## Completed milestones

- 2026-12-30 · P00 · Foundation and reproducible setup. [All three tasks verified](tasks.md#verification-history).
- 2027-01-02 · P01 · Offline crawl and page identity. [All three tasks verified](tasks.md#verification-history).

## Replace the handoff at session end

- Date, task ID, branch or revision if available
- Changed paths and reason
- Exact checks passed, failed and skipped with evidence links
- Open bug IDs and reproducible state
- Next smallest action and expected observation
- New decisions and affected contract files

Keep recent context concise. Archive old handoffs when they obscure the current action. Never store credentials, raw page contents or private URLs.
