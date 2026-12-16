package db

import (
	"context"
	"database/sql"
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func copyExample(t *testing.T) string {
	t.Helper()
	directory := t.TempDir()
	entries, err := os.ReadDir("../../data/example")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		content, err := os.ReadFile(filepath.Join("../../data/example", entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(directory, entry.Name()), content, 0644); err != nil {
			t.Fatal(err)
		}
	}
	return directory
}

func changeLastCell(t *testing.T, directory, file, column, value string) {
	t.Helper()
	path := filepath.Join(directory, file)
	input, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(input).ReadAll()
	input.Close()
	if err != nil {
		t.Fatal(err)
	}
	index := -1
	for position, name := range records[0] {
		if name == column {
			index = position
		}
	}
	if index < 0 {
		t.Fatal(column)
	}
	records[len(records)-1][index] = value
	output, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := csv.NewWriter(output).WriteAll(records); err != nil {
		t.Fatal(err)
	}
	if err := output.Close(); err != nil {
		t.Fatal(err)
	}
}

func datasetDatabase(t *testing.T) *sql.DB {
	t.Helper()
	database := newTestSchema(t)
	var schema string
	if err := database.QueryRow("SELECT current_schema()").Scan(&schema); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PGOPTIONS", "-c search_path="+schema)
	for _, filename := range []string{
		"000001_init_schema.up.sql", "000002_prevent_appointment_overlap.up.sql",
		"000003_book_appointment.up.sql", "000004_register_and_book.up.sql", "000005_manage_appointment.up.sql",
		"000006_appointment_status.up.sql", "000007_prescription_values.up.sql", "000008_close_visit.up.sql",
		"000013_weekly_doctor_workload.up.sql",
	} {
		content, err := os.ReadFile(filepath.Join("../../../db/migrations", filename))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := database.Exec(string(content)); err != nil {
			t.Fatal(err)
		}
	}
	return database
}

func csvCounts(t *testing.T, database *sql.DB) [8]int {
	t.Helper()
	var counts [8]int
	for i, table := range []string{"specialty", "doctor", "patient", "diagnosis", "appointment", "appointment_diagnosis", "medical_conclusion", "prescription"} {
		if err := database.QueryRow("SELECT count(*) FROM " + table).Scan(&counts[i]); err != nil {
			t.Fatal(err)
		}
	}
	return counts
}

func loadCSV(t *testing.T, dir string) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	return command(ctx, "../..", "data", "load", "-dir", dir)
}

func TestImportAtomicity(t *testing.T) {
	database := datasetDatabase(t)
	if _, err := database.Exec("INSERT INTO patient(medical_record_number,full_name,birth_date) VALUES ('BASE','Baseline','2000-01-01')"); err != nil {
		t.Fatal(err)
	}
	before := csvCounts(t, database)
	for _, invalid := range []struct{ column, value string }{
		{"duration_minutes", "oops"}, {"patient_key", "missing"},
	} {
		directory := copyExample(t)
		changeLastCell(t, directory, "appointments.csv", invalid.column, invalid.value)
		err := loadCSV(t, directory)
		if err == nil || !strings.Contains(err.Error(), "appointments.csv:3") {
			t.Fatal("missing file/line diagnostic", err)
		}
		if actual := csvCounts(t, database); actual != before {
			t.Fatal("validation changed database", actual)
		}
	}
	directory := copyExample(t)
	changeLastCell(t, directory, "appointments.csv", "status", "scheduled")
	changeLastCell(t, directory, "appointments.csv", "scheduled_at", "2030-01-07T08:10:00+03:00")
	err := loadCSV(t, directory)
	if err == nil || !strings.Contains(err.Error(), "appointments.csv:3") {
		t.Fatal("expected last-row database error", err)
	}
	if actual := csvCounts(t, database); actual != before {
		t.Fatal("partial data survived", actual)
	}
	changeLastCell(t, directory, "appointments.csv", "scheduled_at", "2030-01-07T08:30:00+03:00")
	if err := loadCSV(t, directory); err != nil {
		t.Fatal(err)
	}
	after := csvCounts(t, database)
	if after != [8]int{1, 1, 2, 1, 2, 1, 1, 1} {
		t.Fatal(after)
	}
	var recordNumber, status string
	err = database.QueryRow(`SELECT p.medical_record_number,a.status FROM appointment a JOIN patient p USING(patient_id) WHERE a.status='completed'`).Scan(&recordNumber, &status)
	if err != nil || recordNumber != "EXAMPLE-P1" || status != "completed" {
		t.Fatal(recordNumber, status, err)
	}
	if err := loadCSV(t, directory); err == nil {
		t.Fatal("duplicate batch was accepted")
	}
	if actual := csvCounts(t, database); actual != after {
		t.Fatal("duplicate changed database")
	}
}

func TestCancelledIntervalCanBeReused(t *testing.T) {
	database := datasetDatabase(t)
	directory := copyExample(t)
	changeLastCell(t, directory, "appointments.csv", "scheduled_at", "2030-01-07T08:10:00+03:00")
	if err := loadCSV(t, directory); err != nil {
		t.Fatal(err)
	}
	var completed, cancelled int
	err := database.QueryRow("SELECT count(*) FILTER (WHERE status='completed'),count(*) FILTER (WHERE status='cancelled') FROM appointment").Scan(&completed, &cancelled)
	if err != nil || completed != 1 || cancelled != 1 {
		t.Fatal(completed, cancelled, err)
	}
}
