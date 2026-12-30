// Package migrations installs Khooj's embedded, ordered SQL migrations.
package migrations

import (
	"context"
	"crypto/sha256"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
)

//go:embed *.up.sql *.down.sql
var scripts embed.FS

var testName = regexp.MustCompile("^khooj_test_[a-f0-9]{32}$")

func validDatabase(name string) bool { return name == "khooj" || testName.MatchString(name) }

func Connect(ctx context.Context, database, password string) (*pgx.Conn, error) {
	if !validDatabase(database) || password == "" {
		return nil, errors.New("invalid migration configuration")
	}
	cfg, err := pgx.ParseConfig("host=127.0.0.1 port=15432 user=khooj dbname=khooj sslmode=disable require_auth=scram-sha-256 connect_timeout=5 search_path=public")
	if err != nil {
		return nil, errors.New("invalid PostgreSQL settings")
	}
	cfg.Database = database
	cfg.Password = password
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return nil, errors.New("cannot connect to local PostgreSQL as khooj")
	}
	return conn, nil
}

// Up serializes runners and commits SQL and the version history atomically.
func Up(ctx context.Context, c *pgx.Conn) (int, error) {
	files, err := fs.Glob(scripts, "*.up.sql")
	if err != nil {
		return 0, err
	}
	tx, err := c.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(1744137)`); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS public.schema_migrations (
 version integer PRIMARY KEY CHECK (version>0),
 filename text UNIQUE NOT NULL,
 checksum text NOT NULL,
 applied_at timestamptz NOT NULL DEFAULT now()
 )`); err != nil {
		return 0, err
	}
	rows, err := tx.Query(ctx, "SELECT version, filename, checksum FROM public.schema_migrations ORDER BY version")
	if err != nil {
		return 0, err
	}
	type record struct {
		Version            int
		Filename, Checksum string
	}
	history, err := pgx.CollectRows(rows, pgx.RowToStructByPos[record])
	if err != nil {
		return 0, err
	}
	if len(history) > len(files) {
		return 0, errors.New("migration history is newer than this build")
	}
	for i, file := range files {
		version := i + 1
		if !strings.HasPrefix(file, fmt.Sprintf("%03d_", version)) {
			return 0, fmt.Errorf("unexpected migration number: %s", file)
		}
		if _, err := scripts.ReadFile(strings.TrimSuffix(file, ".up.sql") + ".down.sql"); err != nil {
			return 0, err
		}
		sql, err := scripts.ReadFile(file)
		if err != nil {
			return 0, err
		}
		checksum := fmt.Sprintf("%x", sha256.Sum256(sql))
		if i < len(history) {
			if history[i] != (record{version, file, checksum}) {
				return 0, fmt.Errorf("migration history mismatch at %s", file)
			}
			continue
		}
		if _, err := tx.Exec(ctx, string(sql)); err != nil {
			return 0, fmt.Errorf("apply %s: %w", file, err)
		}
		if _, err := tx.Exec(ctx, "INSERT INTO public.schema_migrations(version, filename, checksum) VALUES ($1,$2,$3)", version, file, checksum); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return len(files) - len(history), nil
}
