# Session handoff

**Last update** · 2027-01-02 · P01.1 published on main at `fd170fa`. P01.2 verified locally.

**Next** · P01.3. Start with single-worker FIFO tests for seed order, caps of 1, 100 and 200, depth, and a smaller graph ending in `frontier_empty`. Keep the worker fixture-only. Persist jobs, fetches, per-source edges and compressed documents. Reject public input until P02.

The [URL resolver](../internal/urlkey) and [HTML parser](../internal/parser) use `golang.org/x/net` v0.65.0 for IDNA and HTML. This raised the indirect x/text dependency to v0.45.0. The standalone fixture still builds offline with the standard library. [Identity rules](DATABASE_SCHEMA.md#offline-identity-rules) describe same-origin bases, query preservation, extraction and limits. URL normalization does not grant fetch permission. No API, persistence or dashboard contract changed.

Run `go test -count=1 -v ./internal/urlkey ./internal/parser` and [the Docker script](../scripts/test-fixtures.ps1) to reproduce the seed-42 checks. Demo produced 200 distinct texts and 2,000 links. Edge produced 17 HTML pages, 16 texts and 40 links. Keep both outgoing edges of aliases 4 and 8. The empty-query and Unicode sample regressions are [closed](bugs.md#closed-defects). Static HTML extraction does not evaluate CSS or JavaScript. No public fetch or container OS scan ran.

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

## Replace the handoff at session end

- Date, task ID, branch or revision if available
- Changed paths and reason
- Exact checks passed, failed and skipped with evidence links
- Open bug IDs and reproducible state
- Next smallest action and expected observation
- New decisions and affected contract files

Keep recent context concise. Archive old handoffs when they obscure the current action. Never store credentials, raw page contents or private URLs.
