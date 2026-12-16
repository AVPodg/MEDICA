package visits

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func newTestSchema(t *testing.T) *sql.DB {
	t.Helper()
	if os.Getenv("MEDICA_TEST_POSTGRES") != "1" {
		t.Skip("set MEDICA_TEST_POSTGRES=1 and PG* to run PostgreSQL tests")
	}
	admin, err := sql.Open("postgres", "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Close() })
	schema := fmt.Sprintf("visits_%d", time.Now().UnixNano())
	execSQL(t, admin, "CREATE SCHEMA "+schema)
	t.Cleanup(func() { execSQL(t, admin, "DROP SCHEMA "+schema+" CASCADE") })

	database, err := sql.Open("postgres", "search_path="+schema)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	return database
}

func applyMigrations(t *testing.T, database *sql.DB, pattern string) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "db", "migrations", pattern))
	if err != nil || len(files) == 0 {
		t.Fatalf("find migrations %s: %v", pattern, err)
	}
	for _, file := range files {
		sql, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		execSQL(t, database, string(sql))
	}
}

func seedVisit(t *testing.T, database *sql.DB) {
	t.Helper()
	execSQL(t, database, `
		INSERT INTO specialty (name) VALUES ('Therapy');
		INSERT INTO doctor (specialty_id, full_name, license_number) VALUES (1, 'Doctor', 'D1');
		INSERT INTO patient (medical_record_number, full_name, birth_date) VALUES ('P1', 'Patient', '2000-01-01');
		INSERT INTO appointment (doctor_id, patient_id, scheduled_at) VALUES (1, 1, '2030-01-15 10:00+03');
		INSERT INTO diagnosis (code, name) VALUES ('D1', 'First'), ('D2', 'Second');`)
}

func scheduledVisit(t *testing.T) *sql.DB {
	t.Helper()
	database := newTestSchema(t)

	for _, pattern := range []string{"000001_*.up.sql", "000002_*.up.sql", "000006_*.up.sql"} {
		applyMigrations(t, database, pattern)
	}
	seedVisit(t, database)
	return database
}

func execSQL(t *testing.T, database *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := database.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}
