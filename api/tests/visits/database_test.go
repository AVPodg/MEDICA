package visits

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lib/pq"
)

func newDatabase(t *testing.T) *sql.DB {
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

	db, err := sql.Open("postgres", "search_path="+schema)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func applyMigrations(t *testing.T, db *sql.DB, pattern string) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "migrations", pattern))
	if err != nil || len(files) == 0 {
		t.Fatalf("find migrations %s: %v", pattern, err)
	}
	for _, file := range files {
		sql, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		execSQL(t, db, string(sql))
	}
}

func seedVisit(t *testing.T, db *sql.DB) {
	t.Helper()
	execSQL(t, db, `
		INSERT INTO specialty (name) VALUES ('Therapy');
		INSERT INTO doctor (specialty_id, full_name, license_number) VALUES (1, 'Doctor', 'D1');
		INSERT INTO patient (medical_record_number, full_name, birth_date) VALUES ('P1', 'Patient', '2000-01-01');
		INSERT INTO appointment (doctor_id, patient_id, scheduled_at) VALUES (1, 1, '2030-01-15 10:00+03');
		INSERT INTO diagnosis (code, name) VALUES ('D1', 'First'), ('D2', 'Second');`)
}

func scheduledVisit(t *testing.T) *sql.DB {
	t.Helper()
	db := newDatabase(t)
	applyMigrations(t, db, "*.up.sql")
	seedVisit(t, db)
	return db
}

func execSQL(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func requireSQLState(t *testing.T, err error, code string) {
	t.Helper()
	var pgErr *pq.Error
	if !errors.As(err, &pgErr) || string(pgErr.Code) != code {
		t.Fatalf("want SQLSTATE %s, got %v", code, err)
	}
}

func requireQueryValue(t *testing.T, db *sql.DB, query, want string) {
	t.Helper()
	var got string
	if err := db.QueryRow(query).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("%s: got %q, want %q", query, got, want)
	}
}
