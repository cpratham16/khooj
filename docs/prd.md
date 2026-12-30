# Product requirements · Khooj

## Who uses it

A student developer runs crawls, studies failures and compares search behavior. A reviewer can use the same laptop to follow a page from discovery to a search result. Neither needs a cloud account. The experience should work during an interview with intermittent connectivity.

## Product promise

Enter unrelated web addresses, choose how far to explore, then search what has been collected. Starting a new job preserves previous results. Search only covers indexed documents. Explain empty results and index delays rather than implying access to the entire internet.

## User journeys and acceptance

| ID | Action | Observable success |
|---|---|---|
| U1 · Mixed crawl | Paste four full URLs for fruit, wildlife, Go and Java. Select Open web, 100 pages, Start. | The review screen shows four roots. All eligible roots get a turn before descendants. A blocked root has a reason. |
| U2 · Control | Pause at 30 admissions, resume and later clone with a new seed. | No new work starts once paused. Already running work drains. The clone gets a new history. |
| U3 · Search | Search “mango” while a new crawl runs. Switch engines. | Each result has a title, source URL and matched excerpt. Existing results remain usable. The selected engine and freshness are visible. |
| U4 · Present offline | Select the controlled 200-page website or a saved 100-page run. | The first performs a real local crawl. The second plays recorded events without network fetches. The two modes are visibly distinct. |
| U5 · Refresh | Refresh a prior job with a changed page and an unchanged page. | The operator sees changed, unchanged, failed and pending counts. The changed page replaces its old searchable text. |
| U6 · Explain | Inspect a duplicate, a broken link and a page with many incoming links. | See the original source, affected pages and an interactive rank calculation with a pause button. |
| U7 · Recover | Interrupt a worker during the controlled demo. | The UI explains the delay, shows reassigned work and finishes within the original budget. |
| U8 · Measure | Run the same offline benchmark twice. | The operator can compare input fingerprints, throughput, search latency and failures without mixing recorded and live measurements. |

## Release boundaries

**MVP through P04** includes U1–U4, page and depth limits, duplicate URL and exact-text recognition, pause, resume, cancel, clone, ranked keyword search in two engines and live visualization. No topic is required. One default corpus spans all jobs, with optional host or job filters.

**Full local release through P09** adds U5–U8, five strategies, conditional refresh, audit reports, PageRank, bounded recovery, backpressure and tracing. Prioritize correctness and reproducibility over page count. Offer a low-memory demo profile.

**Outside this release** are generated answers, chat, embeddings, vector retrieval, paid deployment, public crawl submission, logged-in or restricted pages, general JavaScript rendering, media indexing, multi-user accounts, Kubernetes and multi-broker operation. A public read-only demo, fuzzy matching, SimHash, custom query grammar, extra storage compression and formal engine-quality comparisons are future decisions.

## Form defaults

- The first screen offers an offline 100-page demo. Live jobs default to Open web, breadth-first order, depth 3, five workers, one request per second per host and a 100-page cap. Show the external-link choice before starting.
- One complete URL per line. Reject bare keywords, credentials, invalid addresses and a budget smaller than the distinct seed count. Explain errors per line. A duplicate line gets a warning and consumes no extra slot.
- Users may choose 100, 200, 1,000, 10,000 or custom. The demo does not promise that a public site has enough reachable pages. Display the actual stopping reason.
- Search defaults to all indexed hosts. A focused strategy uses explicitly supplied words to reorder eligible links. A low score does not exclude another topic.
