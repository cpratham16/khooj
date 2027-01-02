-- Single-worker fixture snapshots. Live jobs and concurrent leases arrive later.
CREATE TABLE jobs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    collection_id uuid NOT NULL REFERENCES collections,
    config jsonb NOT NULL,
    manifest_sha256 text NOT NULL CHECK (length(manifest_sha256) = 64),
    max_pages integer NOT NULL CHECK (max_pages BETWEEN 1 AND 10000),
    max_depth integer NOT NULL CHECK (max_depth BETWEEN 0 AND 20),
    reserved integer NOT NULL DEFAULT 0 CHECK (reserved BETWEEN 0 AND max_pages),
    state text NOT NULL CHECK (state IN ('running','completed')),
    stop_reason text CHECK (stop_reason IN ('page_limit','frontier_empty')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((state = 'completed') = (stop_reason IS NOT NULL)),
    CHECK (stop_reason IS NULL OR (stop_reason = 'page_limit') = (reserved = max_pages))
);

CREATE TABLE urls (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    canonical_url text NOT NULL,
    url_hash bytea NOT NULL UNIQUE CHECK (octet_length(url_hash) = 32),
    host text NOT NULL
);

CREATE TABLE seeds (
    job_id uuid NOT NULL REFERENCES jobs,
    url_id uuid NOT NULL REFERENCES urls,
    ordinal integer NOT NULL CHECK (ordinal BETWEEN 0 AND 49),
    PRIMARY KEY (job_id, url_id),
    UNIQUE (job_id, ordinal)
);

CREATE TABLE frontier (
    job_id uuid NOT NULL REFERENCES jobs,
    url_id uuid NOT NULL REFERENCES urls,
    parent_url_id uuid REFERENCES urls,
    depth integer NOT NULL CHECK (depth BETWEEN 0 AND 20),
    discovery_seq integer NOT NULL CHECK (discovery_seq >= 0),
    state text NOT NULL CHECK (state IN ('queued','settled')),
    reserved_at timestamptz,
    PRIMARY KEY (job_id, url_id),
    UNIQUE (job_id, discovery_seq),
    CHECK ((depth = 0) = (parent_url_id IS NULL)),
    CHECK ((state = 'settled') = (reserved_at IS NOT NULL))
);

CREATE TABLE contents (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    text_hash bytea NOT NULL UNIQUE CHECK (octet_length(text_hash) = 32),
    normalized_text_path text NOT NULL,
    extractor_version text NOT NULL
);

CREATE TABLE fetches (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id uuid NOT NULL,
    url_id uuid NOT NULL,
    attempt integer NOT NULL DEFAULT 1 CHECK (attempt > 0),
    status integer NOT NULL CHECK (status BETWEEN 100 AND 599),
    bytes integer NOT NULL CHECK (bytes >= 0),
    body_digest bytea NOT NULL CHECK (octet_length(body_digest) = 32),
    body_path text NOT NULL,
    content_id uuid REFERENCES contents,
    title text NOT NULL,
    description text NOT NULL,
    redirect_url_id uuid REFERENCES urls,
    FOREIGN KEY (job_id, url_id) REFERENCES frontier,
    UNIQUE (job_id, url_id, attempt),
    CHECK ((status IN (301,302)) = (redirect_url_id IS NOT NULL))
);

CREATE TABLE edges (
    fetch_id uuid NOT NULL REFERENCES fetches,
    target_url_id uuid NOT NULL REFERENCES urls,
    anchor_sample text NOT NULL,
    follow boolean NOT NULL,
    occurrences integer NOT NULL CHECK (occurrences > 0),
    PRIMARY KEY (fetch_id, target_url_id)
);
