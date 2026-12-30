# Session handoff

**Last update** · 2026-12-30 · P00.1 verified locally on main. The renamed documentation was published at `a8dc200`.

**Next** · P00.2. Define loopback-only Compose services and profiles, a local control token and a migration runner. Validate Compose and run migrations twice against a disposable database. Expect zero new changes on the second run.

The checkout started with no manifests. Added a standard-library Go API under cmd/api, a locked React TypeScript shell under ui, and local setup instructions in the [README](../README.md). The [health endpoint](api.md#process-health) reports process health only. No go.sum is needed until an external module is added.

[Verification history](tasks.md#verification-history) records the build, tests, vet and browser checks. The Windows host lacks a C compiler, so the race check ran successfully in Linux Docker. Compose configuration is pending P00.2. No open defects. The test servers were stopped.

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
