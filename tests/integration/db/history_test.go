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

func legacyDatabase(t *testing.T) (context.Context, *sql.DB) {
	t.Helper()
	if os.Getenv("MEDICA_TEST_HISTORY") != "1" {
		t.Skip("set MEDICA_TEST_HISTORY=1 and PG* for a separate empty history test database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	database, err := sql.Open("postgres", "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	var occupied bool
	if err := database.QueryRowContext(ctx, `SELECT EXISTS (SELECT FROM pg_class
        WHERE relnamespace = 'public'::regnamespace AND relkind IN ('r','p','v','m','S','f'))`).Scan(&occupied); err != nil {
		t.Fatal(err)
	}
	if occupied {
		t.Fatal("history tests require a separate empty database")
	}
	t.Cleanup(func() {
		if _, err := database.Exec("DROP SCHEMA public CASCADE; CREATE SCHEMA public; GRANT USAGE ON SCHEMA public TO PUBLIC"); err != nil {
			t.Error(err)
		}
	})
	for _, path := range []string{"historydata/lab2_schema.sql", "historydata/lab2_data.sql"} {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := database.ExecContext(ctx, string(content)); err != nil {
			t.Fatal(err)
		}
	}
	return ctx, database
}

func TestHistoryUpgradePreservesLab2(t *testing.T) {
	ctx, database := legacyDatabase(t)
	if err := runHistory(t, ctx, "migrations"); err != nil {
		t.Fatal(err)
	}
	var patients, appointments, prescriptions, conclusions, total int
	if err := database.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM patient),
        (SELECT count(*) FROM appointment), (SELECT count(*) FROM prescription),
        (SELECT count(*) FROM medical_conclusion), (SELECT count(*) FROM specialty) + (SELECT count(*) FROM doctor) + (SELECT count(*) FROM diagnosis) + (SELECT count(*) FROM appointment_diagnosis)`).Scan(&patients, &appointments, &prescriptions, &conclusions, &total); err != nil {
		t.Fatal(err)
	}
	if patients+appointments+prescriptions+total != 176 || patients != 40 || appointments != 60 || prescriptions != 20 || conclusions != 0 {
		t.Fatalf("legacy counts changed: patients=%d, appointments=%d, prescriptions=%d, conclusions=%d", patients, appointments, prescriptions, conclusions)
	}
	var nextPatient, nextAppointment int64
	err := database.QueryRowContext(ctx, `SELECT patient_id, appointment_id FROM register_and_book(
        'HISTORY-NEW', 'After upgrade', '2000-01-01', NULL, 1, '2040-01-01 10:00+03', 30, 'Control')`).
		Scan(&nextPatient, &nextAppointment)
	if err != nil || nextPatient <= 40 || nextAppointment <= 60 {
		t.Fatalf("identity or booking broken after upgrade: patient=%d, appointment=%d, error=%v", nextPatient, nextAppointment, err)
	}
	if err := runHistory(t, ctx, "migrations"); err == nil {
		t.Fatal("a second legacy upgrade must be rejected")
	}
	t.Log("176 original rows preserved, missing conclusions remain absent, new IDs and booking work, second upgrade rejected")
}

func TestHistoryConflictRollsBackSchema(t *testing.T) {
	ctx, database := legacyDatabase(t)
	if _, err := database.ExecContext(ctx, `INSERT INTO appointment (patient_id, doctor_id, scheduled_at, duration_minutes)
        SELECT patient_id, doctor_id, scheduled_at + interval '1 minute', duration_minutes
        FROM appointment WHERE status <> 'cancelled' ORDER BY appointment_id LIMIT 1`); err != nil {
		t.Fatal(err)
	}
	if err := runHistory(t, ctx, "migrations"); err == nil {
		t.Fatal("overlapping legacy history must be rejected")
	} else {
		t.Log("expected migration error:", err)
	}
	var rows int
	var originalSchema bool
	if err := database.QueryRowContext(ctx, `SELECT count(*),
        to_regclass('public.schema_migrations') IS NULL AND to_regclass('public.medical_conclusion') IS NULL
        FROM appointment`).Scan(&rows, &originalSchema); err != nil {
		t.Fatal(err)
	}
	if rows != 61 || !originalSchema {
		t.Fatalf("failed migration left changes: appointments=%d, original schema=%v", rows, originalSchema)
	}
	t.Log("conflicting history rejected; all 61 visits and the seven-table schema retained")
}

func TestHistoryLowercaseCommitAndLateFailure(t *testing.T) {
	ctx, database := legacyDatabase(t)
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../../../db/migrations")); err != nil {
		t.Fatal(err)
	}
	name := "000002_prevent_appointment_overlap.up.sql"
	content, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	script := strings.TrimSpace(string(content))
	if !strings.HasSuffix(script, "COMMIT;") {
		t.Fatal("expected transaction wrapper")
	}
	writeMigration(t, dir, name, strings.TrimSuffix(script, "COMMIT;")+"commit;")
	writeMigration(t, dir, "000016_probe.up.sql", "SELECT 1 / 0;")
	snapshot := func() string {
		var result strings.Builder
		for _, table := range []string{"patient", "doctor", "specialty", "diagnosis", "appointment", "appointment_diagnosis", "prescription"} {
			var rows string
			if err := database.QueryRowContext(ctx, "SELECT jsonb_agg(to_jsonb(r) ORDER BY to_jsonb(r))::text FROM "+table+" r").Scan(&rows); err != nil {
				t.Fatal(err)
			}
			result.WriteString(rows)
		}
		return result.String()
	}
	before := snapshot()
	if err := runHistory(t, ctx, dir); err == nil || !strings.Contains(err.Error(), "000016_probe") || !strings.Contains(err.Error(), "22012") {
		t.Fatalf("expected division by zero in version 16, got %v", err)
	}
	var original bool
	if err := database.QueryRowContext(ctx, "SELECT to_regclass('public.schema_migrations') IS NULL AND to_regclass('public.medical_conclusion') IS NULL").Scan(&original); err != nil {
		t.Fatal(err)
	}
	if !original || before != snapshot() {
		t.Fatal("history migration committed partial changes")
	}
}
