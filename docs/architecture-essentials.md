# Architecture essentials

- Local Go monorepo with React TypeScript UI. See [architecture](architecture.md) for version families, layout and boundaries. The [verification script](../scripts/verify.ps1) runs the baseline checks. [Recovery tests](../README.md#live-verification-and-recovery) are opt-in because they interrupt the local stack.
- Live HTTP(S), isolated synthetic websites and recorded playback are distinct. Only the first reaches permitted public sites. Keep all control and service ports local.
- Seed-first, fair across hosts, BFS by default. Each job has an atomic budget of distinct admitted URLs. Retries reuse the reservation. Never confuse a page limit with indexed document count.
- PostgreSQL owns job state, reservations, immutable fetches, edges, outbox and replay. Redis holds rebuildable scheduling hints and shared host cooldowns. No new fetches if coordination is unavailable.
- Compressed bodies live on a local volume. Kafka delivers references at least once. Independent Go BM25 and OpenSearch consumers apply monotonic versions. Search stays available while indexing catches up.
- Search all topics together. Use SHA-256 on conservative URL keys and separately on normalized visible text. Keep source aliases and their edges.
- Bound queues, timeouts, graph size and disk use. A stale lease cannot commit. Show pressure reasons and actual concurrency.
- [Tasks](tasks.md) owns progress. [Schema](DATABASE_SCHEMA.md) and [API](api.md) own contracts. Update this summary when the long design changes.
