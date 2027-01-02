package crawl

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cpratham16/khooj/internal/fixture"
	"github.com/cpratham16/khooj/internal/local"
	"github.com/cpratham16/khooj/internal/parser"
	"github.com/cpratham16/khooj/migrations"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestPersistFixture(t *testing.T) {
	name := os.Getenv("KHOOJ_TEST_DATABASE")
	if name == "" {
		t.Skip("run scripts/test-migrations.ps1 with a disposable database")
	}
	if !strings.HasPrefix(name, "khooj_test_") {
		t.Fatal("expected a disposable test database")
	}
	password, err := local.Read("../../secrets", "database_password")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	db, err := migrations.Connect(ctx, name, password)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close(ctx)
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	countJobs := func() int {
		var count int
		if err := db.QueryRow(ctx, "SELECT count(*) FROM jobs").Scan(&count); err != nil {
			t.Fatal(err)
		}
		return count
	}
	exec := func(sql string) {
		if _, err := db.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	// Fail after the job has been inserted, then after the objects have
	// been synced. Neither failed transaction may expose a partial job.
	cfg := config("edge", 100, 3)
	broken, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	broken.Close()
	before := countJobs()
	if _, err := Run(ctx, cfg, db, broken); !errors.Is(err, os.ErrClosed) || countJobs() != before {
		t.Fatal("expected rollback on closed storage", err)
	}
	exec("ALTER TABLE fetches ADD CONSTRAINT reject_test CHECK (status <> 404) NOT VALID")
	var violation *pgconn.PgError
	if _, err := Run(ctx, cfg, db, root); !errors.As(err, &violation) || violation.ConstraintName != "reject_test" || countJobs() != before {
		t.Fatal("expected rollback on rejected fetch", err)
	}
	exec("ALTER TABLE fetches DROP CONSTRAINT reject_test")
	t.Log("storage and database failures rolled back")
	for _, preset := range []string{"edge", "demo"} {
		for _, cap := range []int{1, 100, 200} {
			cfg := config(preset, cap, 3)
			if cap == 1 {
				cfg.Roots = []string{"fruit"}
			}
			result, err := Run(ctx, cfg, db, root)
			if err != nil {
				t.Fatal(err)
			}
			expected := cap
			reason := "page_limit"
			if preset == "edge" && cap > 20 {
				expected = 20
				reason = "frontier_empty"
			}
			if result.Reserved != expected || result.StopReason != reason {
				t.Fatal(result)
			}
			verifySnapshot(t, ctx, db, root, result)
			t.Logf("%s cap=%d settled=%d html=%d groups=%d edges=%d %s", preset, cap, result.Settled, result.FetchedHTML, result.UniqueContent, result.Links, result.StopReason)
		}
	}
	if countJobs() != before+6 {
		t.Fatal("unexpected jobs")
	}
	var live, duplicate int
	if err := db.QueryRow(ctx, `SELECT (SELECT count(*) FROM jobs j JOIN collections c ON c.id=j.collection_id WHERE c.kind='live'),
 (SELECT count(*) FROM contents WHERE text_hash IN (SELECT text_hash FROM contents GROUP BY text_hash HAVING count(*)>1))`).Scan(&live, &duplicate); err != nil || live != 0 || duplicate != 0 {
		t.Fatal("collection or content isolation", err)
	}
}

func verifySnapshot(t *testing.T, ctx context.Context, db *pgx.Conn, root *os.Root, s Summary) {
	t.Helper()
	var reserved, settled, discovered, groups, links int
	var reason, state string
	err := db.QueryRow(ctx, `SELECT reserved,stop_reason,state,
 (SELECT count(*) FROM frontier WHERE job_id=$1 AND state='settled'),
 (SELECT count(*) FROM frontier WHERE job_id=$1),
 (SELECT count(DISTINCT content_id) FROM fetches WHERE job_id=$1),
 (SELECT count(*) FROM edges e JOIN fetches f ON e.fetch_id=f.id WHERE f.job_id=$1)
 FROM jobs WHERE id=$1 AND config->>'preset'=$2 AND max_pages=$3 AND max_depth=$4 AND manifest_sha256=$5`,
		s.JobID, s.Preset, s.MaxPages, s.MaxDepth, s.Manifest).Scan(&reserved, &reason, &state, &settled, &discovered, &groups, &links)
	if err != nil || reserved != s.Reserved || reason != s.StopReason || state != "completed" || settled != s.Settled || discovered != s.Discovered || groups != s.UniqueContent || links != s.Links {
		t.Fatal("invalid persisted counters", err, s)
	}
	corpus, err := fixture.Generate(s.Preset, s.Seed)
	if err != nil {
		t.Fatal(err)
	}
	var m fixture.Manifest
	if err := json.Unmarshal(corpus.JSON(), &m); err != nil {
		t.Fatal(err)
	}
	expected := map[string]fixture.Page{}
	for _, p := range m.Pages {
		expected[p.URL] = p
	}
	rows, err := db.Query(ctx, `SELECT u.canonical_url,q.discovery_seq,q.depth,COALESCE(seed.ordinal,-1),f.status,f.body_path,
 coalesce(c.normalized_text_path,''),coalesce(dest.canonical_url,''),f.title,f.description,
 ARRAY(SELECT target.canonical_url FROM edges e JOIN urls target ON e.target_url_id=target.id WHERE e.fetch_id=f.id)
 FROM fetches f JOIN frontier q USING(job_id,url_id) JOIN urls u ON u.id=f.url_id
 LEFT JOIN seeds seed ON seed.job_id=f.job_id AND seed.url_id=f.url_id
 LEFT JOIN contents c ON c.id=f.content_id LEFT JOIN urls dest ON dest.id=f.redirect_url_id
 WHERE f.job_id=$1 ORDER BY q.discovery_seq`, s.JobID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var address, bodyPath, textPath, location, title, description string
		var seq, depth, ordinal, status int
		var targets []string
		if err := rows.Scan(&address, &seq, &depth, &ordinal, &status, &bodyPath, &textPath, &location, &title, &description, &targets); err != nil {
			t.Fatal(err)
		}
		p, ok := expected[address]
		if !ok || seq != n || depth > s.MaxDepth || status != p.Status || title != p.Title || description != p.Description || location != p.Location || len(targets) != len(p.Links) {
			t.Fatal("invalid fetch", address)
		}
		if n < len(s.Roots) {
			if ordinal != n || depth != 0 || address != "http://"+s.Roots[n]+".khooj.test/" {
				t.Fatal("invalid seed order", address)
			}
		} else if ordinal != -1 || depth == 0 {
			t.Fatal("descendant as seed")
		}
		for _, link := range p.Links {
			if !slices.Contains(targets, link) {
				t.Fatal("lost alias edge", address, link)
			}
		}
		raw := readObject(t, root, bodyPath)
		if len(raw) != p.Bytes || bodyPath != p.SHA256+".gz" {
			t.Fatal("invalid raw body", address)
		}
		if status == 200 {
			parsed, err := parser.Parse(address, raw)
			if err != nil || !bytes.Equal(readObject(t, root, textPath), []byte(parsed.Text)) {
				t.Fatal("invalid compressed text", address, err)
			}
		} else if textPath != "" {
			t.Fatal("non-HTML entered content store")
		}
		n++
	}
	if rows.Err() != nil || n != s.Reserved {
		t.Fatal(rows.Err(), n)
	}
}

func readObject(t *testing.T, root *os.Root, path string) []byte {
	t.Helper()
	file, err := root.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	z, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	b, err := io.ReadAll(io.LimitReader(z, parser.MaxBytes+1))
	if err != nil || fmt.Sprintf("%x.gz", sha256.Sum256(b)) != path {
		t.Fatal("invalid gzip object", err)
	}
	return b
}
