# Session handoff

**Last update** · 2027-01-02 · P00.3 published on main at `26fe5f9`. P01.1 verified locally.

**Next** · P01.2. Write table tests for fragments, ports, tracking parameters, path case, meaningful queries, loops and identical text at different URLs. Then implement normalization and parsing. Preserve the different links on the two aliases in the edge preset.

The [fixture command](../cmd/fixture/main.go) and [generator](../internal/fixture) serve only synthetic pages. Use [the fixture script](../scripts/test-fixtures.ps1) to reproduce both v1 manifests without enabling any public fetch path. The Docker fixture uses a separate network namespace with loopback only. No API job submission, crawling or indexing was added. Keep generated files under ignored reports/.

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
