package migrations

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cpratham16/khooj/internal/local"
)

func TestDatabaseName(t *testing.T) {
	for _, name := range []string{"postgres", "khooj_test_", "khooj_test_live", "khooj host=other", ""} {
		if validDatabase(name) {
			t.Errorf("accepted %q", name)
		}
	}
}

func TestMigrationSafety(t *testing.T) {
	db := os.Getenv("KHOOJ_TEST_DATABASE")
	if db == "" {
		t.Skip("run scripts/test-migrations.ps1 with a disposable database")
	}
	if db == "khooj" || !validDatabase(db) {
		t.Fatal("expected a disposable test database")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	password, err := local.Read("../secrets", "database_password")
	if err != nil {
		t.Fatal(err)
	}
	c, err := Connect(ctx, db, password)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close(ctx)
	var count int
	if err := c.QueryRow(ctx, "SELECT count(*) FROM collections WHERE kind='live' AND name='Default'").Scan(&count); err != nil || count != 1 {
		t.Fatal("default collection missing")
	}
	if _, err := c.Exec(ctx, "INSERT INTO collections(name,kind) VALUES ('Test','invalid')"); err == nil {
		t.Fatal("invalid kind accepted")
	}
	if _, err := c.Exec(ctx, "INSERT INTO collections(name,kind) VALUES ('Test','fixture')"); err != nil {
		t.Fatal(err)
	}
	if n, err := Up(ctx, c); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	if err := c.QueryRow(ctx, "SELECT count(*) FROM collections WHERE name='Test'").Scan(&count); err != nil || count != 1 {
		t.Fatal("lost fixture")
	}
	// Exercise the down scripts and upgrade a populated v1 schema on this disposable copy.
	undo := func(script string, version int) {
		t.Helper()
		sql, err := scripts.ReadFile(script)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.Exec(ctx, string(sql)); err != nil {
			t.Fatal(err)
		}
		if _, err := c.Exec(ctx, "DELETE FROM schema_migrations WHERE version=$1", version); err != nil {
			t.Fatal(err)
		}
	}
	undo("003_fixture_crawl.down.sql", 3)
	if n, err := Up(ctx, c); err != nil || n != 1 {
		t.Fatal("upgrade from v2", n, err)
	}
	undo("003_fixture_crawl.down.sql", 3)
	undo("002_default_collection.down.sql", 2)
	if n, err := Up(ctx, c); err != nil || n != 2 {
		t.Fatal("upgrade", n, err)
	}
	if err := c.QueryRow(ctx, "SELECT count(*) FROM collections").Scan(&count); err != nil || count != 2 {
		t.Fatal("upgrade lost data")
	}
	if _, err := c.Exec(ctx, "UPDATE schema_migrations SET checksum=repeat('f',64) WHERE version=1"); err != nil {
		t.Fatal(err)
	}
	if _, err := Up(ctx, c); err == nil || !strings.Contains(err.Error(), "history") {
		t.Fatal("accepted inconsistent history")
	}
	undo("003_fixture_crawl.down.sql", 3)
	undo("002_default_collection.down.sql", 2)
	undo("001_collections.down.sql", 1)
	// Force version 2 to fail after version 1 has run. Both DDL and history must roll back.
	if _, err := c.Exec(ctx, "ALTER TABLE schema_migrations ADD CONSTRAINT first_only CHECK (version=1)"); err != nil {
		t.Fatal(err)
	}
	if _, err := Up(ctx, c); err == nil {
		t.Fatal("unexpected success on conflicting schema")
	}
	if err := c.QueryRow(ctx, "SELECT count(*) FROM schema_migrations").Scan(&count); err != nil || count != 0 {
		t.Fatal("recorded a failed migration")
	}
	var rolledBack bool
	if err := c.QueryRow(ctx, "SELECT to_regclass('public.collections') IS NULL").Scan(&rolledBack); err != nil || !rolledBack {
		t.Fatal("DDL was not rolled back")
	}
	if _, err := c.Exec(ctx, "ALTER TABLE schema_migrations DROP CONSTRAINT first_only"); err != nil {
		t.Fatal(err)
	}
	second, err := Connect(ctx, db, password)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close(ctx)
	type result struct {
		n   int
		err error
	}
	done := make(chan result, 1)
	go func() { n, err := Up(ctx, second); done <- result{n, err} }()
	n, err := Up(ctx, c)
	other := <-done
	if err != nil || other.err != nil || !((n == 3 && other.n == 0) || (n == 0 && other.n == 3)) {
		t.Fatal("concurrent upgrade", n, err, other)
	}
}
