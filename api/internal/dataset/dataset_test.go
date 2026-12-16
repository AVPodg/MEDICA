package dataset

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestGenerateReproducibly(t *testing.T) {
	first, second := filepath.Join(t.TempDir(), "first"), filepath.Join(t.TempDir(), "second")
	if _, err := Generate(first, 1000, 42); err != nil {
		t.Fatal(err)
	}
	if _, err := Generate(second, 1000, 42); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(first)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		left, _ := os.ReadFile(filepath.Join(first, file.Name()))
		right, _ := os.ReadFile(filepath.Join(second, file.Name()))
		if !bytes.Equal(left, right) {
			t.Fatal("files differ:", file.Name())
		}
	}
	batch, err := Read(first)
	if err != nil {
		t.Fatal(err)
	}
	if batch.Counts().OperationalRows() < 1000 || len(batch.Appointments) != 1000 {
		t.Fatal(batch.Counts())
	}
	previous := batch.Appointments[200]
	followUp := batch.Appointments[800]
	if previous.Status != "completed" || followUp.Status != "scheduled" || previous.PatientKey != followUp.PatientKey || !previous.Start.Before(followUp.Start) {
		t.Fatal("expected a return visit after a completed appointment")
	}
	changed := filepath.Join(t.TempDir(), "changed")
	if _, err := Generate(changed, 1000, 43); err != nil {
		t.Fatal(err)
	}
	left, _ := os.ReadFile(filepath.Join(first, "patients.csv"))
	right, _ := os.ReadFile(filepath.Join(changed, "patients.csv"))
	if bytes.Equal(left, right) {
		t.Fatal("seed did not change patients")
	}
}

func TestLargeGeneratedDataset(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "large")
	if _, err := Generate(directory, 100000, 42); err != nil {
		t.Fatal(err)
	}
	batch, err := Read(directory)
	if err != nil {
		t.Fatal(err)
	}
	if len(batch.Appointments) != 100000 || batch.Counts().OperationalRows() < 100000 {
		t.Fatal(batch.Counts())
	}
	doctorEnd, patientEnd := map[string]time.Time{}, map[string]time.Time{}
	statuses := map[string]bool{}
	durations := map[int]bool{}
	adjacent := false
	for _, appointment := range batch.Appointments {
		if appointment.Start.Before(doctorEnd[appointment.DoctorKey]) || appointment.Start.Before(patientEnd[appointment.PatientKey]) {
			t.Fatal("overlapping generated intervals", appointment.Key)
		}
		if appointment.Start.Equal(doctorEnd[appointment.DoctorKey]) {
			adjacent = true
		}
		end := appointment.Start.Add(time.Duration(appointment.Duration) * time.Minute)
		doctorEnd[appointment.DoctorKey] = end
		patientEnd[appointment.PatientKey] = end
		statuses[appointment.Status] = true
		durations[appointment.Duration] = true
	}
	if !adjacent || !durations[10] || !durations[240] || len(statuses) != 3 {
		t.Fatal("missing boundary scenarios")
	}
	if batch.Counts().Prescriptions >= batch.Counts().Conclusions {
		t.Fatal("missing visits without prescriptions")
	}
}

func copyExample(t *testing.T) string {
	t.Helper()
	directory := t.TempDir()
	entries, err := os.ReadDir("../../../data/example")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		content, err := os.ReadFile(filepath.Join("../../../data/example", entry.Name()))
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
	if os.Getenv("MEDICA_TEST_POSTGRES") != "1" {
		t.Skip("set MEDICA_TEST_POSTGRES=1 and PG*")
	}
	owner, err := sql.Open("postgres", "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { owner.Close() })
	schema := fmt.Sprintf("dataset_%d", time.Now().UnixNano())
	if _, err := owner.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := owner.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Error(err)
		}
	})
	database, err := sql.Open("postgres", "search_path="+schema)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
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

func snapshot(t *testing.T, database *sql.DB) Counts {
	t.Helper()
	transaction, err := database.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer transaction.Rollback()
	counts, err := databaseCounts(context.Background(), transaction)
	if err != nil {
		t.Fatal(err)
	}
	return counts
}

func TestImportAtomicity(t *testing.T) {
	database := datasetDatabase(t)
	if _, err := database.Exec("INSERT INTO patient(medical_record_number,full_name,birth_date) VALUES ('BASE','Baseline','2000-01-01')"); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, database)
	for _, invalid := range []struct{ column, value string }{
		{"duration_minutes", "oops"}, {"patient_key", "missing"},
	} {
		directory := copyExample(t)
		changeLastCell(t, directory, "appointments.csv", invalid.column, invalid.value)
		_, err := Read(directory)
		if err == nil || !strings.Contains(err.Error(), "appointments.csv:3") {
			t.Fatal("missing file/line diagnostic", err)
		}
		if actual := snapshot(t, database); actual != before {
			t.Fatal("validation changed database", actual)
		}
	}
	directory := copyExample(t)
	changeLastCell(t, directory, "appointments.csv", "status", "scheduled")
	changeLastCell(t, directory, "appointments.csv", "scheduled_at", "2030-01-07T08:10:00+03:00")
	batch, err := Read(directory)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Import(context.Background(), database, batch, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "appointments.csv:3") {
		t.Fatal("expected last-row database error", err)
	}
	if actual := snapshot(t, database); actual != before {
		t.Fatal("partial data survived", actual)
	}
	changeLastCell(t, directory, "appointments.csv", "scheduled_at", "2030-01-07T08:30:00+03:00")
	batch, err = Read(directory)
	if err != nil {
		t.Fatal(err)
	}
	actual, err := Import(context.Background(), database, batch, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if actual != batch.Counts() {
		t.Fatal(actual)
	}
	after := snapshot(t, database)
	if !reflect.DeepEqual(difference(after, before), actual) {
		t.Fatal(after, actual)
	}
	var recordNumber, status string
	err = database.QueryRow(`SELECT p.medical_record_number,a.status FROM appointment a JOIN patient p USING(patient_id) WHERE a.status='completed'`).Scan(&recordNumber, &status)
	if err != nil || recordNumber != "EXAMPLE-P1" || status != "completed" {
		t.Fatal(recordNumber, status, err)
	}
	if _, err := Import(context.Background(), database, batch, io.Discard); err == nil {
		t.Fatal("duplicate batch was accepted")
	}
	if actual := snapshot(t, database); actual != after {
		t.Fatal("duplicate changed database")
	}
}

func TestCancelledIntervalCanBeReused(t *testing.T) {
	database := datasetDatabase(t)
	directory := copyExample(t)
	changeLastCell(t, directory, "appointments.csv", "scheduled_at", "2030-01-07T08:10:00+03:00")
	batch, err := Read(directory)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Import(context.Background(), database, batch, io.Discard); err != nil {
		t.Fatal(err)
	}
	var completed, cancelled int
	err = database.QueryRow("SELECT count(*) FILTER (WHERE status='completed'),count(*) FILTER (WHERE status='cancelled') FROM appointment").Scan(&completed, &cancelled)
	if err != nil || completed != 1 || cancelled != 1 {
		t.Fatal(completed, cancelled, err)
	}
}
