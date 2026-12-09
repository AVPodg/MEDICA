package audit

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

func applicationRole() string {
	if role := os.Getenv("DB_APP_USER"); role != "" {
		return role
	}
	return "medica_app"
}

func installOperationFixturesIfMissing(t *testing.T, operationContext context.Context, owner *sql.DB) {
	t.Helper()
	var installed bool
	if err := owner.QueryRowContext(operationContext, "SELECT to_regprocedure('public.book(bigint,bigint,timestamptz,integer,text)') IS NOT NULL").Scan(&installed); err != nil {
		t.Fatal(err)
	}
	if !installed {
		content, err := os.ReadFile("testdata/operations.sql")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := owner.ExecContext(operationContext, string(content)); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_, err := owner.Exec(`DROP FUNCTION public.close_visit(bigint,text,jsonb,jsonb);
				DROP FUNCTION public.cancel(bigint);
				DROP FUNCTION public.reschedule(bigint,timestamptz,integer);
				DROP FUNCTION public.register_and_book(varchar,text,date,varchar,bigint,timestamptz,integer,text);
				DROP FUNCTION public.book(bigint,bigint,timestamptz,integer,text);`)
			if err != nil {
				t.Error(err)
			}
		})
		t.Log("using test doubles for missing stages 03/04")
	} else {
		t.Log("using installed booking and clinical operations")
	}
}

func openApplicationConnection(t *testing.T, operationContext context.Context, owner *sql.DB) (*sql.DB, string) {
	t.Helper()
	quote := func(value string) string {
		return "'" + strings.ReplaceAll(strings.ReplaceAll(value, `\`, `\\`), "'", `\'`) + "'"
	}
	app, err := sql.Open("postgres", "user="+quote(applicationRole())+" password="+quote(os.Getenv("DB_APP_PASSWORD")))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Close() })
	var actualUser, migrationUser string
	if err := app.QueryRowContext(operationContext, "SELECT current_user").Scan(&actualUser); err != nil {
		t.Fatal(err)
	}
	if err := owner.QueryRowContext(operationContext, "SELECT current_user").Scan(&migrationUser); err != nil {
		t.Fatal(err)
	}
	if actualUser != applicationRole() || actualUser == migrationUser {
		t.Fatalf("expected different real application and migration connections: app=%s, migration=%s", actualUser, migrationUser)
	}
	return app, migrationUser
}

func begin(t *testing.T, operationContext context.Context, database *sql.DB) *sql.Tx {
	t.Helper()
	transaction, err := database.BeginTx(operationContext, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { transaction.Rollback() })
	return transaction
}

func execute(t *testing.T, operationContext context.Context, transaction *sql.Tx, statement string) {
	t.Helper()
	if _, err := transaction.ExecContext(operationContext, statement); err != nil {
		t.Fatal(err)
	}
}

func migrationSQL(t *testing.T, filename string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("..", "..", "..", "migrations", filename))
	if err != nil {
		t.Fatal(err)
	}

	return strings.TrimPrefix(strings.TrimSuffix(strings.TrimSpace(string(content)), "COMMIT;"), "BEGIN;")
}

func installTestDatabase(t *testing.T, operationContext context.Context, database *sql.DB) {
	t.Helper()
	transaction := begin(t, operationContext, database)
	if _, err := transaction.ExecContext(operationContext, "SELECT set_config('medica.app_role', $1, true)", applicationRole()); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := transaction.QueryRowContext(operationContext, `SELECT count(*) FROM pg_class
		WHERE relnamespace = 'public'::regnamespace AND relkind IN ('r', 'p', 'v', 'm', 'S', 'f')`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("audit tests require a separate empty database; do not point PGDATABASE at the application database")
	}
	execute(t, operationContext, transaction, `CREATE TABLE public.schema_migrations (
		version bigint PRIMARY KEY, filename text NOT NULL, applied_at timestamptz NOT NULL DEFAULT now())`)
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "migrations", "*.up.sql"))
	if err != nil || len(files) == 0 {
		t.Fatalf("find migrations: files=%v, error=%v", files, err)
	}
	sort.Strings(files)
	for _, file := range files {
		execute(t, operationContext, transaction, migrationSQL(t, filepath.Base(file)))
	}
	execute(t, operationContext, transaction, `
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
	for table, recordID := range map[string]int{"specialty": 1, "patient": 2, "doctor": 2, "appointment": 1003, "prescription": 2001} {
		if _, err := transaction.ExecContext(operationContext, "SELECT setval(pg_get_serial_sequence($1, $2), $3, true)", "public."+table, table+"_id", recordID); err != nil {
			t.Fatal(err)
		}
	}
	if err := transaction.Commit(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupContext, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		cleanupTransaction, err := database.BeginTx(cleanupContext, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer cleanupTransaction.Rollback()
		if _, err := cleanupTransaction.ExecContext(cleanupContext, "SELECT set_config('medica.app_role', $1, true)", applicationRole()); err != nil {
			t.Error(err)
			return
		}
		for index := len(files) - 1; index >= 0; index-- {
			filename := strings.TrimSuffix(filepath.Base(files[index]), ".up.sql") + ".down.sql"
			if _, err := cleanupTransaction.ExecContext(cleanupContext, migrationSQL(t, filename)); err != nil {
				t.Errorf("cleanup %s: %v", filename, err)
				return
			}
		}
		if _, err := cleanupTransaction.ExecContext(cleanupContext, "DROP TABLE public.schema_migrations"); err != nil {
			t.Error(err)
			return
		}
		if err := cleanupTransaction.Commit(); err != nil {
			t.Error(err)
		}
	})
}
