# Database contract · v1

PostgreSQL is authoritative. This is a proposed logical model for migrations. Use UUID identifiers unless specified, timestamptz in UTC, bigint counters and text enums with CHECK constraints. PK means primary key, FK means foreign key, UQ means unique. Foreign keys default to restricted deletion. Add created_at to every table and updated_at to mutable rows.

## Installed schema

P00.2 installs `schema_migrations` (version, filename, SHA-256 checksum and application time) and `collections` with a single live collection named `Default`. The Go runner embeds sequential numbered SQL pairs, holds a transaction-scoped advisory lock, checks the recorded history and commits all pending changes together. An unexpected version or changed up script fails the run. The CLI supports only `up`. Down scripts are exercised on disposable databases.

[Migration 003](../migrations/003_fixture_crawl.up.sql) installs the offline subset of `jobs`, `urls`, `seeds`, `frontier`, `fetches`, `contents` and `edges`. Each fixture collection is identified by preset and manifest checksum. The job holds the normalized settings, checksum, max depth, cap, reservation count and stop reason. Zero-based seed ordinals and frontier discovery sequences preserve FIFO order. The settled prefix has one fetch per URL. Queued rows beyond the cap have no reservation. Links can target URLs outside the admitted prefix or beyond the depth bound. Redirect locations have their own foreign key and do not contribute HTML edges.

The worker publishes a complete snapshot in one transaction. Fetches store the status, metadata, byte count, body digest and gzip filename. Contents store the text digest, extractor version and gzip filename. The [object store](../internal/storage/objects.go) writes beneath `data/fixtures/`, syncs and closes temporary files, renames them by SHA-256 and checks existing bytes before reuse. A failed transaction can leave unreferenced objects for later reuse. Retry with a new job. Partial jobs and mid-crawl resume are unavailable in this version. The table below describes the broader target model.

The local database owner `khooj` has no superuser, role creation or database creation privileges. The Compose bootstrap and [disposable database test](../scripts/test-migrations.ps1) use the container's admin role to create databases. Only the test database is removed.

## Tables and relationships

| Table | Keys and main fields | Update rule |
|---|---|---|
| collections | id PK, name UQ, kind live/fixture | Default live corpus accepts unrelated topics. Keep fixtures isolated. |
| jobs | id PK, collection_id FK, parent_id nullable FK jobs, request_key UQ, request_digest, config JSONB, state, reserved, max_pages, stop_reason, next_seq | Check 0 ≤ reserved ≤ max_pages. Freeze original config. Audit edits. |
| urls | id PK, canonical_url, url_hash bytea UQ, host | SHA-256 of canonical URL. Check full value on collision and fail safely. |
| seeds | job_id FK, url_id FK, ordinal | Composite PK (job_id,url_id). Unique ordinal per job. |
| frontier | job_id FK, url_id FK, parent_url_id FK nullable, depth, state, priority, discovery_seq, reserved_at, due_at, lease_token, lease_until, attempts | PK (job_id,url_id). Never clear reserved_at on retry. |
| host_state | host PK, next_allowed_at, blocked_until, updated_at | Durable shared cooldown. Cache robots by origin separately. |
| fetches | id PK, job_id + url_id FK frontier, attempt, status nullable, outcome, duration_ms, bytes, etag, last_modified, body_digest, content_id FK nullable, effective_url_id FK nullable, error_code | Append only, UQ (job_id,url_id,attempt). Store failures and 304 responses too. |
| contents | id PK, text_hash UQ, normalized_text_path, extractor_version, simhash nullable | Immutable extracted text. Exact match requires normalized equality. An empty extraction is not an indexable document. |
| sources | collection_id FK, url_id FK, content_id FK, fetch_id FK, title, description, etag, last_modified, variant_key, last_checked, last_changed, status | PK (collection_id,url_id). Current representation and alias mapping. |
| documents | id PK, collection_id FK, content_id FK, representative_url_id FK, version bigint, active | UQ (collection_id,content_id). One result per exact group per corpus. Keep tombstones. |
| edges | fetch_id FK, target_url_id FK, anchor_sample, follow, occurrences | PK (fetch_id,target_url_id). Retain edges for every alias, even when search collapses it. |
| schedules | id PK, collection_id FK, template_job_id FK, next_run, interval_seconds, enabled | Claim due rows under lock. Skip overlapping refreshes. |
| events | job_id FK, seq bigint, occurred_at, elapsed_ms, type, payload JSONB | PK (job_id,seq). Append in commit order for replay. |
| outbox | event_id PK, job_id FK, document_id FK, version, operation, payload JSONB, attempts, due_at, published_at | UQ (document_id,version). Publish after commit, acknowledge after broker success. |
| index_receipts | engine, document_id FK, applied_version, indexed_at, state, error_code | PK (engine,document_id). Advance monotonically after durable index commit. |
| rank_runs | id PK, job_id FK, graph_digest, damping, iteration_count, residual, converged | Freeze graph parameters. Save final computed run separately from UI experiments. |
| ranks | run_id FK, document_id FK, score double precision | PK (run_id,document_id). Nonnegative scores, validate mass before publishing. |

## Offline identity rules

[URL keys](../internal/urlkey/urlkey.go) accept HTTP(S) references up to 8,192 bytes before and after resolution. Convert Unicode hostnames with IDNA, resolve literal dot segments, default an empty path to `/` and remove default ports and fragments. Strip only the case-sensitive decoded names `utm_source`, `utm_medium`, `utm_campaign`, `utm_term`, `utm_content`, `gclid` and `fbclid`. Keep all remaining fields in their original order and encoding. Reject credentials, invalid ports, malformed escapes and ambiguous backslashes. A key does not authorize network access.

The [parser](../internal/parser/parser.go) expects successful UTF-8 HTML up to 5 MiB after decompression. Use only the first head base with an href and fall back to the source URL if it is invalid or changes origin. Collapse body whitespace and insert boundaries around block elements. Skip hidden subtrees, scripts, styles, templates, noscript and iframe content. CSS and JavaScript are not evaluated. Title and description stay separate from visible text. Compare both the text SHA-256 and the full nonempty text for exact duplicates.

Inspect the first 500 visible anchors with an href per source. Flag additional anchors as truncated and continue extracting text. Preserve self-links. Combine repeated targets in first-seen order with their occurrence count and a UTF-8 anchor sample of at most 160 bytes. An edge permits following when at least one occurrence allows it and the page has no robots nofollow directive. Keep noindex and nofollow flags for the caller. P01.2 computes these values in memory. Durable writes begin in P01.3.

## Indexes and invariants

- Queue lookup on frontier(job_id,state,due_at,priority) and partial lease index on lease_until where state is leased. Add edges(target_url_id), fetches(job_id,outcome), urls(host), schedules(next_run) where enabled and pending outbox(due_at) where published_at is null.
- Normalize scheme, hostname and default ports. Strip fragments and a reviewed list of tracking keys. Preserve query multiplicity and order, encoded separators, path case and trailing slashes. Do not force HTTPS or merge www aliases. Hash visible text separately from stored raw bytes.
- Claim inside a transaction. Lock job then candidate in stable order. Test state, limits and cooldown. A first claim increments reserved and stamps reserved_at together. At cap, allow reserved retries to drain. Replace the lease token on reassignment. Completion must match the current unexpired token.
- A 304 with a valid previous body reuses that representation and re-enqueues its eligible links. Without a stored representation, retry once unconditionally. A 200 with unchanged text can still change links or metadata. Update those independently and reindex visible metadata if needed.
- On changed text, detach the old source, elect a stable remaining representative or tombstone the empty group, then join/create the new group. Update affected versions and outbox rows in one transaction. Keep older fetches immutable. Only the newest valid fetch may advance source state.
- Treat 404/410 as removal candidates. A second consecutive confirmed absence on a later refresh retires the source. Failed or blocked requests never delete prior content. A noindex instruction removes that source from eligible results immediately.
- The outbox and index consumers are at least once. Apply only newer versions, including deletions, inside the index writer. A consumer crash after write can redeliver the same version safely. Reconcile receipts against active documents and tombstones.

## Evolution and recovery

Use numbered up/down SQL pairs and a schema version table. Apply new nullable fields, backfill, deploy readers and writers, validate constraints, then remove obsolete fields in a later migration. Test a blank install and upgrade from a populated prior schema. Use a disposable copy for rollback tests. Never roll back a live volume automatically. Keep body files and database backups consistent. Restore scheduling hints from durable state and regenerate both indexes from active rows.
