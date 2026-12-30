# Session handoff

**Last update** · 2026-12-30 · P00.1 published on main at `a1c6c47`. P00.2 verified locally.

**Next** · P00.3. Add liveness, readiness, a dashboard status strip and a local verification script. Stop a test dependency and verify a useful readiness reason while liveness remains healthy, then verify recovery.

The [README](../README.md) covers local setup and PowerShell checks. P00.2 added Compose services, setup credentials, the [control check](api.md#local-control-check), pgx migrations and Windows ACL protection. The local Khooj database is initialized. The five containers and test servers are stopped. Retain the existing secrets folder with the named volumes.

[Verification history](tasks.md#verification-history) includes the disposable database runs, API checks, Linux race test and advisory checks. [BUG-001](bugs.md#closed-defects) is closed. The check for application dependency readiness is pending P00.3.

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

No phase has closed yet. Use tasks.md for individual checks. Append verified phase ID, date and report link here after each phase closes.

## Replace the handoff at session end

- Date, task ID, branch or revision if available
- Changed paths and reason
- Exact checks passed, failed and skipped with evidence links
- Open bug IDs and reproducible state
- Next smallest action and expected observation
- New decisions and affected contract files

Keep recent context concise. Archive old handoffs when they obscure the current action. Never store credentials, raw page contents or private URLs.
