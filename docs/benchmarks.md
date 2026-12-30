# Benchmark and failure test protocol

**No measurements have been recorded.** Run only against isolated synthetic origins. Reject public hosts in the benchmark binary and deny external egress from its worker network. A fixture identifier selects a private manifest. Never add a general bypass to the live URL policy.

## Workloads

| Preset | Pages | Purpose |
|---|---:|---|
| edge | 20 | Known loops, broken links, redirects, duplicate text and a dangling node |
| demo | 100 or 200 | Four topic roots, connected graph and exactly reachable target size |
| baseline | 1,000 | Stable comparison across worker counts |
| scale | 10,000 | Optional local target after checking disk and memory |
| faults | 200 | Deterministic slow responses, errors and worker loss |

Generate clean data with seed 42, four hosts, mean 10 links per page and 8 KiB target HTML. Reserve a chain or spanning tree so every clean page is reachable within the configured depth. For fault runs set explicit disjoint response classes and record expected unique content separately. Keep the clean and fault results separate. Use an accelerated clock only inside the isolated fixture scheduler and disclose it in the report.

## Planned command interface after P08

```sh
go run ./cmd/bench generate --preset demo --pages 100 --seed 42
go run ./cmd/bench run --preset demo --workers 5 --runs 3
go run ./cmd/bench run --preset baseline --workers 1,5,10 --runs 3
go run ./cmd/bench run --preset faults --workers 5 --runs 3
```

The runner should generate missing manifests deterministically and record the digest. Use new test collections per trial. Do not truncate the user's database. Warm up once, then measure three runs. Separate crawl duration from indexing drain time. Record a fixed list of at least 100 queries per engine and distinguish cold from warm conditions. Report sample counts with percentiles. Mark too-small samples explicitly.

## Failure drills

| Injection | Observation that passes |
|---|---|
| Worker stopped after reservation | Original slot reused, stale completion rejected |
| Redis stopped and restored | Claims pause, host cooldown preserved, pending queue rebuilt |
| Kafka stopped | Outbox grows to configured pressure limit, new admissions pause, recovery drains once |
| Indexer slowed | Lag rises, effective concurrency falls, UI explains pressure |
| Storage below reserve in test adapter | Claims stop, no broken content references |
| Second crawl with changed fixture | 304 reuse, changed result replaces obsolete terms, 5xx preserves prior content |

## Report template

Save a sanitized Markdown summary and raw JSON/CSV locally under reports/run-ID/. Record date, revision, OS, CPU, RAM allocation, engine versions, fixture seed and digest, job settings, logging profile, commands, warm-up policy and any skipped checks.

| Trial | Admitted | Settled | Unique | Indexed | Crawl s | Drain s | Pages/s | p50/p95/p99 ms | Peak RSS MiB | Index MiB | Peak lag | Recovery s |
|---|---|---|---|---|---|---|---|---|---|---|---|---|

Define pages/s as settled distinct URLs divided by wall-clock crawl seconds. Report successful HTML responses separately. Search times measure client request through complete response. Recovery time starts at injected failure and ends at the first recovered completion. Compare counts to the manifest, explain differences, and record median and range across runs. Never report a target as a benchmark.
