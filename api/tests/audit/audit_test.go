package audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"
)

type queryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type auditEvent struct {
	operation string
	old, new  []byte
}

func TestAudit(t *testing.T) {
	if os.Getenv("MEDICA_TEST_POSTGRES") != "1" {
		t.Skip("set MEDICA_TEST_POSTGRES=1 and PG* settings for a separate empty test database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	db, err := sql.Open("postgres", "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	installTestDatabase(t, ctx, db)

	t.Run("committed_operations", func(t *testing.T) {
		for _, table := range []string{"appointment", "prescription"} {
			t.Run(table, func(t *testing.T) { testCommittedOperations(t, ctx, db, table) })
		}
	})
	t.Run("transaction_rollback", func(t *testing.T) {
		for _, table := range []string{"appointment", "prescription"} {
			for _, operation := range []string{"INSERT", "UPDATE", "DELETE"} {
				t.Run(table+"/"+operation, func(t *testing.T) {
					testRollback(t, ctx, db, table, operation)
				})
			}
		}
	})
	t.Run("failed_multirow_statement", func(t *testing.T) {
		before := auditCount(t, ctx, db)
		tx := begin(t, ctx, db)
		_, err := tx.ExecContext(ctx, `
			INSERT INTO public.prescription
			    (appointment_id, medication_name, single_dose, dose_unit, times_per_day, duration_days)
			VALUES (1001, 'Valid', 1, 'mg', 1, 1), (1001, 'Invalid', 0, 'mg', 1, 1)`)
		var pgErr *pq.Error
		if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
			t.Fatalf("expected dose constraint violation, got %v", err)
		}
		if err := tx.Rollback(); err != nil {
			t.Fatal(err)
		}
		if got := auditCount(t, ctx, db); got != before {
			t.Fatalf("failed statement changed audit count: %d -> %d", before, got)
		}
		var count int
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM public.prescription").Scan(&count); err != nil || count != 1 {
			t.Fatalf("failed statement left prescriptions: count=%d, error=%v", count, err)
		}
	})
	t.Run("down_and_up_preserve_domain_rows", func(t *testing.T) {
		tx := begin(t, ctx, db)
		before := snapshot(t, ctx, tx, "appointment", 1001)
		execute(t, ctx, tx, migrationSQL(t, "000009_audit_appointments_prescriptions.down.sql"))
		var removed bool
		if err := tx.QueryRowContext(ctx, `
			SELECT to_regclass('public.audit_log') IS NULL
			    AND to_regprocedure('public.audit_row_change()') IS NULL
			    AND NOT EXISTS (SELECT FROM pg_trigger
			        WHERE tgrelid IN ('public.appointment'::regclass, 'public.prescription'::regclass)
			          AND tgname IN ('appointment_audit_change', 'prescription_audit_change'))`).Scan(&removed); err != nil || !removed {
			t.Fatalf("down did not remove the audit objects: removed=%v, error=%v", removed, err)
		}
		requireJSON(t, snapshot(t, ctx, tx, "appointment", 1001), before)
		execute(t, ctx, tx, migrationSQL(t, "000009_audit_appointments_prescriptions.up.sql"))
		execute(t, ctx, tx, "UPDATE public.appointment SET complaint = 'After reinstall' WHERE appointment_id = 1001")
		requireEvents(t, ctx, tx, "appointment", 1001, []auditEvent{
			{"UPDATE", before, snapshot(t, ctx, tx, "appointment", 1001)},
		})
		// Cleanup rolls this experiment back, restoring the original journal too.
	})
}

func testCommittedOperations(t *testing.T, ctx context.Context, db *sql.DB, table string) {
	tx := begin(t, ctx, db)
	id, insert, update, remove := statements(table)
	execute(t, ctx, tx, insert)
	inserted := snapshot(t, ctx, tx, table, id)
	execute(t, ctx, tx, update)
	updated := snapshot(t, ctx, tx, table, id)
	execute(t, ctx, tx, remove)
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	// Read after COMMIT: all three audit records survive even though the row is gone.
	requireEvents(t, ctx, db, table, id, []auditEvent{
		{"INSERT", nil, inserted}, {"UPDATE", inserted, updated}, {"DELETE", updated, nil},
	})
	if got := snapshot(t, ctx, db, table, id); got != nil {
		t.Fatalf("deleted row still exists: %s", got)
	}
}

func testRollback(t *testing.T, ctx context.Context, db *sql.DB, table, operation string) {
	id, insert, _, _ := statements(table)
	statement := insert
	if operation != "INSERT" {
		id = 1003 // An appointment without prescriptions can be deleted.
		if table == "prescription" {
			id = 2001
		}
		if operation == "UPDATE" {
			field := "complaint"
			if table == "prescription" {
				field = "instructions"
			}
			statement = fmt.Sprintf("UPDATE public.%s SET %s = 'Rolled back' WHERE %s_id = %d", table, field, table, id)
		} else {
			statement = fmt.Sprintf("DELETE FROM public.%s WHERE %s_id = %d", table, table, id)
		}
	}
	beforeRow := snapshot(t, ctx, db, table, id)
	beforeAudit := auditCount(t, ctx, db)
	tx := begin(t, ctx, db)
	execute(t, ctx, tx, statement)
	if got := auditCount(t, ctx, tx); got != beforeAudit+1 {
		t.Fatalf("operation did not create an audit record inside transaction: got %d, want %d", got, beforeAudit+1)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if got := auditCount(t, ctx, db); got != beforeAudit {
		t.Fatalf("audit survived ROLLBACK: got %d, want %d", got, beforeAudit)
	}
	requireJSON(t, snapshot(t, ctx, db, table, id), beforeRow)
}

func statements(table string) (int64, string, string, string) {
	if table == "appointment" {
		return 1002, `INSERT INTO public.appointment
			(appointment_id, patient_id, doctor_id, scheduled_at, duration_minutes, complaint)
			OVERRIDING SYSTEM VALUE VALUES (1002, 2, 2, '2030-01-03 10:00+03', 30, 'Initial')`,
			"UPDATE public.appointment SET complaint = 'Changed' WHERE appointment_id = 1002",
			"DELETE FROM public.appointment WHERE appointment_id = 1002"
	}
	return 2002, `INSERT INTO public.prescription
		(prescription_id, appointment_id, medication_name, single_dose, dose_unit, times_per_day, duration_days, instructions)
		OVERRIDING SYSTEM VALUE VALUES (2002, 1001, 'Test medication', 1.25, 'mg', 2, 7, 'Initial')`,
		"UPDATE public.prescription SET single_dose = 2.5, instructions = 'Changed' WHERE prescription_id = 2002",
		"DELETE FROM public.prescription WHERE prescription_id = 2002"
}

func requireEvents(t *testing.T, ctx context.Context, q queryer, table string, id int64, want []auditEvent) {
	t.Helper()
	var count int
	if err := q.QueryRowContext(ctx, "SELECT count(*) FROM public.audit_log WHERE table_name = $1 AND row_id = $2", table, id).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != len(want) {
		t.Fatalf("%s %d: got %d audit records, want %d", table, id, count, len(want))
	}
	for i, event := range want {
		var operation string
		var oldData, newData []byte
		var changedAt time.Time
		err := q.QueryRowContext(ctx, `SELECT operation, old_data, new_data, changed_at
			FROM public.audit_log WHERE table_name = $1 AND row_id = $2
			ORDER BY audit_id LIMIT 1 OFFSET $3`, table, id, i).Scan(&operation, &oldData, &newData, &changedAt)
		if err != nil {
			t.Fatal(err)
		}
		if operation != event.operation || changedAt.IsZero() {
			t.Fatalf("unexpected operation or missing timestamp: %s, %v", operation, changedAt)
		}
		requireJSON(t, oldData, event.old)
		requireJSON(t, newData, event.new)
	}
}

func snapshot(t *testing.T, ctx context.Context, q queryer, table string, id int64) []byte {
	t.Helper()
	var data []byte
	err := q.QueryRowContext(ctx, fmt.Sprintf("SELECT to_jsonb(r) FROM public.%s AS r WHERE %s_id = $1", table, table), id).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func requireJSON(t *testing.T, got, want []byte) {
	t.Helper()
	var actual, expected any
	if got != nil {
		if err := json.Unmarshal(got, &actual); err != nil {
			t.Fatal(err)
		}
	}
	if want != nil {
		if err := json.Unmarshal(want, &expected); err != nil {
			t.Fatal(err)
		}
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("row snapshot mismatch:\ngot  %s\nwant %s", got, want)
	}
}

func auditCount(t *testing.T, ctx context.Context, q queryer) int {
	t.Helper()
	var count int
	if err := q.QueryRowContext(ctx, "SELECT count(*) FROM public.audit_log").Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func begin(t *testing.T, ctx context.Context, db *sql.DB) *sql.Tx {
	t.Helper()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { tx.Rollback() })
	return tx
}

func execute(t *testing.T, ctx context.Context, tx *sql.Tx, statement string) {
	t.Helper()
	if _, err := tx.ExecContext(ctx, statement); err != nil {
		t.Fatal(err)
	}
}

func migrationSQL(t *testing.T, filename string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("..", "..", "..", "migrations", filename))
	if err != nil {
		t.Fatal(err)
	}
	// The test controls the transaction; remove only the outer migration wrapper.
	return strings.TrimPrefix(strings.TrimSuffix(strings.TrimSpace(string(content)), "COMMIT;"), "BEGIN;")
}

func installTestDatabase(t *testing.T, ctx context.Context, db *sql.DB) {
	t.Helper()
	tx := begin(t, ctx, db)
	if _, err := tx.ExecContext(ctx, "SELECT set_config('medica.app_role', $1, true)", applicationRole()); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM pg_class
		WHERE relnamespace = 'public'::regnamespace AND relkind IN ('r', 'p', 'v', 'm', 'S', 'f')`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("audit tests require a separate empty database; do not point PGDATABASE at the application database")
	}
	execute(t, ctx, tx, `CREATE TABLE public.schema_migrations (
		version bigint PRIMARY KEY, filename text NOT NULL, applied_at timestamptz NOT NULL DEFAULT now())`)
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "migrations", "*.up.sql"))
	if err != nil || len(files) == 0 {
		t.Fatalf("find migrations: files=%v, error=%v", files, err)
	}
	sort.Strings(files)
	for _, file := range files {
		execute(t, ctx, tx, migrationSQL(t, filepath.Base(file)))
	}
	execute(t, ctx, tx, `
		INSERT INTO public.specialty (specialty_id, name) OVERRIDING SYSTEM VALUE VALUES (1, 'Audit specialty');
		INSERT INTO public.patient (patient_id, medical_record_number, full_name, birth_date)
		    OVERRIDING SYSTEM VALUE VALUES (1, 'AUDIT-1', 'Patient 1', '2000-01-01'), (2, 'AUDIT-2', 'Patient 2', '2000-01-01');
		INSERT INTO public.doctor (doctor_id, specialty_id, license_number, full_name)
		    OVERRIDING SYSTEM VALUE VALUES (1, 1, 'AUDIT-L1', 'Doctor 1'), (2, 1, 'AUDIT-L2', 'Doctor 2');
		INSERT INTO public.appointment (appointment_id, patient_id, doctor_id, scheduled_at, complaint)
		    OVERRIDING SYSTEM VALUE VALUES (1001, 1, 1, '2030-01-01 10:00+03', 'Initial'), (1003, 2, 2, '2030-01-02 10:00+03', 'Initial');
		INSERT INTO public.prescription
		    (prescription_id, appointment_id, medication_name, single_dose, dose_unit, times_per_day, duration_days, instructions)
		    OVERRIDING SYSTEM VALUE VALUES (2001, 1001, 'Baseline medication', 1, 'mg', 1, 1, 'Initial');`)
	for table, id := range map[string]int{"specialty": 1, "patient": 2, "doctor": 2, "appointment": 1003, "prescription": 2001} {
		if _, err := tx.ExecContext(ctx, "SELECT setval(pg_get_serial_sequence($1, $2), $3, true)", "public."+table, table+"_id", id); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		cleanupTx, err := db.BeginTx(cleanupCtx, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer cleanupTx.Rollback()
		if _, err := cleanupTx.ExecContext(cleanupCtx, "SELECT set_config('medica.app_role', $1, true)", applicationRole()); err != nil {
			t.Error(err)
			return
		}
		for i := len(files) - 1; i >= 0; i-- {
			filename := strings.TrimSuffix(filepath.Base(files[i]), ".up.sql") + ".down.sql"
			if _, err := cleanupTx.ExecContext(cleanupCtx, migrationSQL(t, filename)); err != nil {
				t.Errorf("cleanup %s: %v", filename, err)
				return
			}
		}
		if _, err := cleanupTx.ExecContext(cleanupCtx, "DROP TABLE public.schema_migrations"); err != nil {
			t.Error(err)
			return
		}
		if err := cleanupTx.Commit(); err != nil {
			t.Error(err)
		}
	})
}
