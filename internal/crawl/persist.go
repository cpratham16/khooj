package crawl

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/cpratham16/khooj/internal/storage"
	"github.com/cpratham16/khooj/internal/urlkey"
	"github.com/jackc/pgx/v5"
)

// Run publishes one complete offline snapshot. A failure rolls back all
// database rows. Synced objects can be checked and reused on the next run.
func Run(ctx context.Context, cfg Config, db *pgx.Conn, root *os.Root) (Summary, error) {
	r, err := prepare(cfg)
	if err != nil {
		return Summary{}, err
	}
	err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		collection := fmt.Sprintf("fixture:%s:%s", cfg.Preset, r.summary.Manifest)
		err := tx.QueryRow(ctx, `WITH corpus AS (
    INSERT INTO collections(name,kind) VALUES ($1,'fixture')
    ON CONFLICT(name) DO UPDATE SET name=excluded.name WHERE collections.kind='fixture'
    RETURNING id
   ) INSERT INTO jobs(collection_id,config,manifest_sha256,max_pages,max_depth,state)
   SELECT id,$2,$3,$4,$5,'running' FROM corpus RETURNING id::text`,
			collection, r.cfg, r.summary.Manifest, cfg.MaxPages, cfg.MaxDepth).Scan(&r.summary.JobID)
		if err != nil {
			return err
		}
		if err := r.walk(ctx); err != nil {
			return err
		}
		return r.persist(ctx, tx, root)
	})
	if err != nil {
		return Summary{}, err
	}
	return r.summary, nil
}

// Collect all referenced identities, even when a link is beyond the depth
// limit or the page budget. No such target earns a fetch record.
func (r *traversal) persist(ctx context.Context, tx pgx.Tx, root *os.Root) error {
	urls := map[string]string{}
	contents := map[[32]byte]string{}
	bodies := make([]storage.Object, len(r.visits))
	identities := &pgx.Batch{}
	for _, q := range r.queue {
		urls[q.URL] = ""
	}
	for i, v := range r.visits {
		if err := ctx.Err(); err != nil {
			return err
		}
		body, err := storage.Put(root, v.Body)
		if err != nil {
			return err
		}
		bodies[i] = body
		if v.Location != "" {
			urls[v.Location] = ""
		}
		for _, edge := range v.Page.Edges {
			urls[edge.Target.URL] = ""
		}
		if v.Page.Text == "" {
			continue
		}
		digest := v.Page.TextHash
		if _, ok := contents[digest]; ok {
			continue
		}
		text, err := storage.Put(root, []byte(v.Page.Text))
		if err != nil {
			return err
		}
		contents[digest] = ""
		identities.Queue(`INSERT INTO contents(text_hash,normalized_text_path,extractor_version) VALUES($1,$2,'v1')
   ON CONFLICT(text_hash) DO UPDATE SET text_hash=excluded.text_hash
   WHERE contents.normalized_text_path=excluded.normalized_text_path RETURNING id::text`, digest[:], text.Path).QueryRow(func(row pgx.Row) error {
			var id string
			if err := row.Scan(&id); err != nil {
				return err
			}
			contents[digest] = id
			return nil
		})
	}
	// Use manifest order for consistent lock acquisition across jobs.
	for _, p := range r.orderedPages {
		address := p.URL
		if _, ok := urls[address]; !ok {
			continue
		}
		key, err := urlkey.Normalize(address)
		if err != nil {
			return err
		}
		u, err := url.Parse(address)
		if err != nil {
			return err
		}
		identities.Queue(`INSERT INTO urls(canonical_url,url_hash,host) VALUES($1,$2,$3)
   ON CONFLICT(url_hash) DO UPDATE SET url_hash=excluded.url_hash
   WHERE urls.canonical_url=excluded.canonical_url RETURNING id::text`, address, key.Hash[:], u.Hostname()).QueryRow(func(row pgx.Row) error {
			var id string
			if err := row.Scan(&id); err != nil {
				return err
			}
			urls[address] = id
			return nil
		})
	}
	if err := tx.SendBatch(ctx, identities).Close(); err != nil {
		return err
	}
	job := r.summary.JobID
	batch := &pgx.Batch{}
	for i, q := range r.queue {
		id := urls[q.URL]
		if q.Depth == 0 {
			batch.Queue("INSERT INTO seeds(job_id,url_id,ordinal) VALUES($1,$2,$3)", job, id, i)
		}
		var parent any
		if q.Parent != "" {
			parent = urls[q.Parent]
		}
		var reserved *time.Time
		state := "queued"
		if i < len(r.visits) {
			state = "settled"
			reserved = &r.visits[i].ReservedAt
		}
		batch.Queue(`INSERT INTO frontier(job_id,url_id,parent_url_id,depth,discovery_seq,state,reserved_at)
     VALUES($1,$2,$3,$4,$5,$6,$7)`, job, id, parent, q.Depth, i, state, reserved)
		if reserved == nil {
			continue
		}
		v := r.visits[i]
		var content, redirect any
		if v.Page.Text != "" {
			content = contents[v.Page.TextHash]
		}
		if v.Location != "" {
			redirect = urls[v.Location]
		}
		batch.Queue(`INSERT INTO fetches(job_id,url_id,status,bytes,body_digest,body_path,content_id,title,description,redirect_url_id)
   VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, job, id, v.Status, len(v.Body), bodies[i].Digest[:], bodies[i].Path, content, v.Page.Title, v.Page.Description, redirect)
		for _, e := range v.Page.Edges {
			batch.Queue(`INSERT INTO edges(fetch_id,target_url_id,anchor_sample,follow,occurrences)
    VALUES((SELECT id FROM fetches WHERE job_id=$1 AND url_id=$2 AND attempt=1),$3,$4,$5,$6)`,
				job, id, urls[e.Target.URL], e.Anchor, e.Follow, e.Occurrences)
		}
	}
	batch.Queue(`UPDATE jobs SET state='completed',reserved=$2,stop_reason=$3,updated_at=clock_timestamp() WHERE id=$1`, job, r.summary.Reserved, r.summary.StopReason)
	return tx.SendBatch(ctx, batch).Close()
}
