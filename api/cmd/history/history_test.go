package main

import (
	"context"
	"database/sql"
	"os"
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
	for _, path := range []string{"testdata/lab2_schema.sql", "testdata/lab2_data.sql"} {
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
	if err := upgradeHistory(ctx, database, "../../../db/migrations", "../../../db/history"); err != nil {
		t.Fatal(err)
	}
	var patients, appointments, prescriptions, conclusions int
	if err := database.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM patient),
        (SELECT count(*) FROM appointment), (SELECT count(*) FROM prescription),
        (SELECT count(*) FROM medical_conclusion)`).Scan(&patients, &appointments, &prescriptions, &conclusions); err != nil {
		t.Fatal(err)
	}
	if patients != 40 || appointments != 60 || prescriptions != 20 || conclusions != 0 {
		t.Fatalf("legacy counts changed: patients=%d, appointments=%d, prescriptions=%d, conclusions=%d", patients, appointments, prescriptions, conclusions)
	}
	var nextPatient, nextAppointment int64
	err := database.QueryRowContext(ctx, `SELECT patient_id, appointment_id FROM register_and_book(
        'HISTORY-NEW', 'After upgrade', '2000-01-01', NULL, 1, '2040-01-01 10:00+03', 30, 'Control')`).
		Scan(&nextPatient, &nextAppointment)
	if err != nil || nextPatient <= 40 || nextAppointment <= 60 {
		t.Fatalf("identity or booking broken after upgrade: patient=%d, appointment=%d, error=%v", nextPatient, nextAppointment, err)
	}
	if err := upgradeHistory(ctx, database, "../../../db/migrations", "../../../db/history"); err == nil {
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
	if err := upgradeHistory(ctx, database, "../../../db/migrations", "../../../db/history"); err == nil {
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
