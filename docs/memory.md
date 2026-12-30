# Session handoff

**Last update** · 2026-12-29 · Planning package prepared. No application milestone verified.

**Next** · P00.1. Inspect existing manifests, repository status and installed tools before creating files. The interrupted setup in the original scratch workspace initialized Go module khooj, go.sum and an npm package under ui/ with dependencies. No Go or React application was implemented there. These manifests are outside this documentation archive. A fresh recipient may have only the planning files.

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

Planning documents only. Use tasks.md for individual checks. Append verified phase ID, date and report link here after each phase closes.

## Replace the handoff at session end

- Date, task ID, branch or revision if available
- Changed paths and reason
- Exact checks passed, failed and skipped with evidence links
- Open bug IDs and reproducible state
- Next smallest action and expected observation
- New decisions and affected contract files

Keep recent context concise. Archive old handoffs when they obscure the current action. Never store credentials, raw page contents or private URLs.
