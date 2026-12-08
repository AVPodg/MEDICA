package main

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeFile(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestMigrationOrder(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"10_second.up.sql", "2_first.up.sql", "2_first.down.sql"} {
		writeFile(t, dir, name, "")
	}
	files, err := migrationsIn(dir)
	if err != nil || len(files) != 2 || files[0].version != 2 || files[1].version != 10 {
		t.Fatalf("files = %v, error = %v", files, err)
	}
	writeFile(t, dir, "002_duplicate.up.sql", "")
	if _, err := migrationsIn(dir); err == nil {
		t.Fatal("expected duplicate version error")
	}
}

func TestPostgresMigrations(t *testing.T) {
	if os.Getenv("MEDICA_TEST_POSTGRES") != "1" {
		t.Skip("set MEDICA_TEST_POSTGRES=1 and PG* connection settings")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := sql.Open("postgres", "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	// All objects, including the version table, disappear when this session ends.
	if _, err := conn.ExecContext(ctx, "SET search_path = pg_temp"); err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	const first = "000001_create_probe.up.sql"
	const second = "000002_insert_probe.up.sql"
	fixture := func(name string) string {
		t.Helper()
		body, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	checkState := func(wantVersions string, wantRows int) {
		t.Helper()
		var versions string
		var rows int
		err := conn.QueryRowContext(ctx, `
			SELECT string_agg(version::text, ',' ORDER BY version),
			       (SELECT count(*) FROM migration_probe)
			FROM schema_migrations`).Scan(&versions, &rows)
		if err != nil || versions != wantVersions || rows != wantRows {
			t.Fatalf("versions = %q, rows = %d, error = %v", versions, rows, err)
		}
	}

	writeFile(t, dir, first, fixture(first))
	for _, failure := range []string{"SELECT 1 / 0;", "COMMIT;"} {
		writeFile(t, dir, second, fixture(second)+failure)
		if err := migrate(ctx, conn, dir); err == nil || !strings.Contains(err.Error(), second) {
			t.Fatalf("expected failure in %s, got %v", second, err)
		}
		checkState("1", 0)
	}

	writeFile(t, dir, second, fixture(second))
	for i := 0; i < 2; i++ {
		if err := migrate(ctx, conn, dir); err != nil {
			t.Fatal(err)
		}
		checkState("1,2", 1)
	}
}
