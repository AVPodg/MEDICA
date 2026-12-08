package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	_ "github.com/lib/pq"
)

type migration struct {
	version int64
	name    string
}

var filename = regexp.MustCompile(`^([0-9]+)_(.+)\.up\.sql$`)
var transactionWrapper = regexp.MustCompile(`(?is)^\s*BEGIN\s*;\s*(.*?)\s*\bCOMMIT\s*;\s*$`)

func migrationsIn(dir string) ([]migration, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []migration
	seen := make(map[int64]string)
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".up.sql") {
			continue
		}
		match := filename.FindStringSubmatch(name)
		if match == nil {
			return nil, fmt.Errorf("invalid migration filename: %s", name)
		}
		version, err := strconv.ParseInt(match[1], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if previous, ok := seen[version]; ok {
			return nil, fmt.Errorf("duplicate version %d: %s and %s", version, previous, name)
		}
		seen[version] = name
		files = append(files, migration{version, name})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].version < files[j].version })
	return files, nil
}

func apply(ctx context.Context, conn *sql.Conn, dir string, file migration) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var applied bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)", file.version).Scan(&applied); err != nil {
		return err
	}
	if applied {
		return nil
	}
	script, err := os.ReadFile(filepath.Join(dir, file.name))
	if err != nil {
		return err
	}
	body := string(script)
	if match := transactionWrapper.FindStringSubmatch(body); match != nil {
		body = match[1]
	}
	if _, err := tx.ExecContext(ctx, "SELECT pg_temp.apply_sql($1)", body); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations (version, filename) VALUES ($1, $2)", file.version, file.name); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	log.Printf("applied %s", file.name)
	return nil
}

func migrate(ctx context.Context, conn *sql.Conn, dir string) error {
	files, err := migrationsIn(dir)
	if err != nil {
		return err
	}

	// Serialize the entire run, including the first creation of the version table.
	const lockID int64 = 0x4d4544494341 // MEDICA
	if _, err := conn.ExecContext(ctx, "SELECT pg_advisory_lock($1)", lockID); err != nil {
		return err
	}
	defer conn.ExecContext(ctx, "SELECT pg_advisory_unlock($1)", lockID)

	// A function cannot commit or roll back its caller's transaction. Passing SQL
	// as data also preserves semicolons inside comments, strings and function bodies.
	_, err = conn.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version bigint PRIMARY KEY,
			filename text NOT NULL,
			applied_at timestamptz NOT NULL DEFAULT now()
		);
		CREATE OR REPLACE FUNCTION pg_temp.apply_sql(script text) RETURNS void
		LANGUAGE plpgsql AS $$ BEGIN EXECUTE script; END $$;`)
	if err != nil {
		return err
	}
	for _, file := range files {
		if err := apply(ctx, conn, dir, file); err != nil {
			return fmt.Errorf("%s: %w", file.name, err)
		}
	}
	return nil
}

func run() error {
	db, err := sql.Open("postgres", "")
	if err != nil {
		return err
	}
	defer db.Close()
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	dir := os.Getenv("MIGRATIONS_DIR")
	if dir == "" {
		dir = "/migrations"
	}
	return migrate(ctx, conn, dir)
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
