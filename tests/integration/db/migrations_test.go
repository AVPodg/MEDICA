package db

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	createProbe = "000001_create_probe.up.sql"
	insertProbe = "000002_insert_probe.up.sql"
)

func TestFailedMigrationCanBeFixedAndRetried(t *testing.T) {
	operationContext, connection := openTemporaryMigrationSession(t)
	directory := t.TempDir()
	insert := readFixture(t, insertProbe)
	writeMigration(t, directory, createProbe, readFixture(t, createProbe))
	writeMigration(t, directory, insertProbe, insert+"\nSELECT 1 / 0;")

	err := runMigrate(t, operationContext, directory)
	requireMigrationError(t, err, insertProbe)
	requireMigrationState(t, operationContext, connection, "1", 0)

	writeMigration(t, directory, insertProbe, insert)
	if err := runMigrate(t, operationContext, directory); err != nil {
		t.Fatal(err)
	}
	requireMigrationState(t, operationContext, connection, "1,2", 1)
}

func TestRepeatedRunSkipsAppliedVersions(t *testing.T) {
	operationContext, connection := openTemporaryMigrationSession(t)
	if err := runMigrate(t, operationContext, "migratedata"); err != nil {
		t.Fatal(err)
	}
	if err := runMigrate(t, operationContext, "migratedata"); err != nil {
		t.Fatal(err)
	}
	requireMigrationState(t, operationContext, connection, "1,2", 1)
}

func TestMigrationCannotCommitPartialChanges(t *testing.T) {
	operationContext, connection := openTemporaryMigrationSession(t)
	directory := t.TempDir()
	writeMigration(t, directory, createProbe, readFixture(t, createProbe))
	writeMigration(t, directory, insertProbe, readFixture(t, insertProbe)+"\nCOMMIT;")

	err := runMigrate(t, operationContext, directory)
	requireMigrationError(t, err, insertProbe)
	requireMigrationState(t, operationContext, connection, "1", 0)
}

func openTemporaryMigrationSession(t *testing.T) (context.Context, *sql.Conn) {
	t.Helper()
	if os.Getenv("MEDICA_TEST_POSTGRES") != "1" {
		t.Skip("set MEDICA_TEST_POSTGRES=1 and PG* connection settings")
	}
	operationContext, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	database := newTestSchema(t)
	var schema string
	if err := database.QueryRow("SELECT current_schema()").Scan(&schema); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PGOPTIONS", "-c search_path="+schema)
	connection, err := database.Conn(operationContext)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connection.Close() })
	return operationContext, connection
}

func runMigrate(t *testing.T, ctx context.Context, dir string) error {
	path, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("MIGRATIONS_DIR", path)
	return command(ctx, "../../../db", "migrate")
}

func readFixture(t *testing.T, filename string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("migratedata", filename))
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func requireMigrationError(t *testing.T, err error, filename string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), filename) {
		t.Fatalf("expected failure in %s, got %v", filename, err)
	}
}

func requireMigrationState(t *testing.T, operationContext context.Context, connection *sql.Conn, wantVersions string, wantRows int) {
	t.Helper()
	const versionsQuery = "SELECT string_agg(version::text, ',' ORDER BY version) FROM schema_migrations"
	var versions string
	if err := connection.QueryRowContext(operationContext, versionsQuery).Scan(&versions); err != nil {
		t.Fatal(err)
	}
	if versions != wantVersions {
		t.Fatalf("applied versions = %q, want %q", versions, wantVersions)
	}

	var rows int
	if err := connection.QueryRowContext(operationContext, "SELECT count(*) FROM migration_probe").Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != wantRows {
		t.Fatalf("rows in migration_probe = %d, want %d", rows, wantRows)
	}
}
