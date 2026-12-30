# Session handoff

**Last update** · 2026-12-30 · P00.2 published on main at `afc130d`. P00.3 verified locally.

**Next** · P01.1. Generate the deterministic 200-page and 20-page fixture presets. Verify identical manifest digests for the same seed and version, and reach all four topic roots without external DNS.

The [README](../README.md) covers local setup, verification and opt-in outage tests. [Liveness and readiness](api.md#process-health) feed the dashboard status strip and Diagnostics. The local Khooj database is initialized. Retain the existing secrets folder with the named volumes.

[Verification history](tasks.md#verification-history) includes all four API routes, individual and simultaneous outages, recovery, credential rejection, disposable database checks, Linux race tests and the dashboard. The Windows host ran Linux race tests in Docker. Native WSL2 execution was skipped. [BUG-001](bugs.md#closed-defects) remains closed.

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
