# Benchmark and failure test protocol

**No throughput measurements have been recorded.** Run only against isolated synthetic origins. Reject public hosts in the benchmark binary and deny external egress from its worker network. A fixture identifier selects a private manifest. Never add a general bypass to the live URL policy.

## Bounded crawl checks

Run `go test -count=1 -v ./internal/crawl` for traversal checks and `./scripts/test-migrations.ps1` with PostgreSQL running for persisted results. The latter creates a disposable database and uses a temporary object directory. At seed 42 use just `fruit` for cap 1 and all four roots for the other cases. The default depth is 3.

| Preset | Cap | Settled URLs | HTML | Distinct texts | HTML links | Stop reason |
|---|---:|---:|---:|---:|---:|---|
| demo | 1 | 1 | 1 | 1 | 10 | page_limit |
| demo | 100 | 100 | 100 | 100 | 1,000 | page_limit |
| demo | 200 | 200 | 200 | 200 | 2,000 | page_limit |
| edge | 1 | 1 | 1 | 1 | 7 | page_limit |
| edge | 100 or 200 | 20 | 17 | 16 | 40 | frontier_empty |

Depth zero visits only the selected roots. At depth one the four roots reach 32 demo URLs or all 20 edge URLs. In the default edge order the first eight admissions are manifest positions 0, 1, 2, 3, 4, 8, 12 and 16. The [FIFO tests](../internal/crawl/crawl_test.go) check the full edge order and the [database tests](../internal/crawl/persist_test.go) read back the gzip files and links.

## Fixture manifests

The [fixture command](../cmd/fixture/main.go) generates version `v1`. A manifest contains the version, preset, seed, four roots and an ordered page list. The roots are the fruit, wildlife, Go and Java hosts under `khooj.test`. Each page records the URL, HTTP status, ordered links, byte length and body SHA-256. A successful document has a content group, title and description where present. Redirects have a separate location. Group labels describe expected equality of visible text within that preset.

Run `go test -count=1 -v -run '^TestFixtureIdentity$' ./internal/parser` to check those labels against the extracted text. The [test](../internal/parser/fixture_test.go) normalizes a variant of each URL with mixed case, an explicit default port, a tracking key and a fragment. It checks the response digest, then compares the independently expected body text and its SHA-256, metadata, ordered edges and group membership for every successful page. It counts redirects and missing responses separately.

The checksum covers exactly the emitted UTF-8 JSON bytes without a BOM or trailing newline. Pages are interleaved by topic. For seed 42 the following checksums are pinned in [TestPresets](../internal/fixture/corpus_test.go).

| Preset | SHA-256 |
|---|---|
| `demo` | `03247a044a6edde6b77a1913d152a3789ba757c1771f6b22f25ed64efb06c196` |
| `edge` | `8166b701d712339d5b770d4920efa4ebf0621f876431e6a731c34e1931236d38` |

**Demo.** Every root links to the other three. A fixed spanning tree reaches all 200 pages within two hops from the four roots. Seeded links fill the remaining slots to ten distinct links per page. All pages return 200, have distinct text and include whitespace padding to exactly 8,192 bytes. Padding contributes no searchable words.

**Edge.** The four roots reach every URL in at most one hop. There are 17 HTML responses, one 301, one 302 and one 404. Forty HTML links exclude the two HTTP redirect hops. Page indices below are zero-based positions in the manifest.

| Case | Expected result |
|---|---|
| Duplicate | 4 and 8 share visible text but link to 5 and 9 respectively, leaving 16 text groups |
| Broken target | 19 receives links from 3, 5 and 6 |
| Redirect chain | 17 → 16 → 4, with 302 then 301 then 200 |
| Cycles | 7 links to itself and 12 and 13 link to each other |
| Metadata | 9 omits its title and 10 omits its description |
| Dangling document | 15 has no outgoing links |

Run [the isolated verification script](../scripts/test-fixtures.ps1) to regenerate the manifests. These checks verify the generator and HTTP server. Scheduled crawl counts and indexing performance require later phases.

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
