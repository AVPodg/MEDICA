package visits

import (
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestVisitReports(t *testing.T) {
	database := newTestSchema(t)
	applyMigrations(t, database, "000001_*.up.sql")
	execSQL(t, database, `
		INSERT INTO specialty (name) VALUES ('Therapy');
		INSERT INTO doctor (specialty_id, license_number, full_name)
			VALUES (1, 'D1', 'Doctor One'), (1, 'D2', 'Doctor Two');
		INSERT INTO patient (medical_record_number, full_name, birth_date)
			VALUES ('P1', 'Patient One', '2000-01-01'), ('P2', 'Patient Two', '2000-01-02');
		INSERT INTO diagnosis (code, name) VALUES ('D1', 'Primary'), ('D2', 'Secondary');
		INSERT INTO appointment (doctor_id, patient_id, scheduled_at, status)
			VALUES (1, 1, '2030-01-15 09:30+03', 'completed');
		INSERT INTO appointment_diagnosis (appointment_id, diagnosis_id, is_primary)
			VALUES (1, 1, true);
	`)
	for _, pattern := range []string{"000002_*.up.sql", "000006_*.up.sql", "000011_*.up.sql"} {
		applyMigrations(t, database, pattern)
	}
	execSQL(t, database, `
		INSERT INTO appointment (doctor_id, patient_id, scheduled_at) VALUES
			(1, 1, '2030-01-15 10:00+03'),
			(2, 2, '2030-01-15 10:00+03'),
			(1, 1, '2030-01-15 10:30+03'),
			(1, 2, '2030-01-15 11:00+03');
		INSERT INTO medical_conclusion (appointment_id, conclusion_text) VALUES (4, 'Follow-up');
		INSERT INTO appointment_diagnosis (appointment_id, diagnosis_id, is_primary)
			VALUES (4, 1, true), (4, 2, false);
		UPDATE appointment SET status = 'completed' WHERE appointment_id = 4;
	`)

	t.Run("schedule_by_doctor_and_period", func(t *testing.T) {
		rows := queryReport(t, database, "doctor_schedule.sql", 1, "2030-01-15 07:00+00", "2030-01-15 08:00+00")
		type entry struct {
			appointmentID, doctorID, patientID int
			doctor, patient, start, status     string
			duration                           int
		}
		var got []entry
		for rows.Next() {
			var scheduleEntry entry
			var start time.Time
			if err := rows.Scan(&scheduleEntry.appointmentID, &scheduleEntry.doctorID, &scheduleEntry.doctor, &scheduleEntry.patientID, &scheduleEntry.patient,
				&start, &scheduleEntry.duration, &scheduleEntry.status); err != nil {
				t.Fatal(err)
			}
			scheduleEntry.start = start.UTC().Format(time.RFC3339)
			got = append(got, scheduleEntry)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		want := []entry{
			{2, 1, 1, "Doctor One", "Patient One", "2030-01-15T07:00:00Z", "scheduled", 30},
			{4, 1, 1, "Doctor One", "Patient One", "2030-01-15T07:30:00Z", "completed", 30},
		}
		if !slices.Equal(got, want) {
			t.Fatalf("schedule = %+v, want %+v", got, want)
		}
	})

	t.Run("history_preserves_every_visit_once", func(t *testing.T) {
		rows := queryReport(t, database, "patient_visit_history.sql", 1)
		type visit struct {
			appointmentID, patientID, doctorID int
			doctor, start, status              string
			duration                           int
			conclusion, code, diagnosis        sql.NullString
		}
		var got []visit
		for rows.Next() {
			var visitResult visit
			var start time.Time
			if err := rows.Scan(&visitResult.appointmentID, &visitResult.patientID, &visitResult.doctorID, &visitResult.doctor,
				&start, &visitResult.duration, &visitResult.status, &visitResult.conclusion, &visitResult.code, &visitResult.diagnosis); err != nil {
				t.Fatal(err)
			}
			visitResult.start = start.UTC().Format(time.RFC3339)
			got = append(got, visitResult)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		empty := sql.NullString{}
		code := sql.NullString{String: "D1", Valid: true}
		primary := sql.NullString{String: "Primary", Valid: true}
		want := []visit{
			{4, 1, 1, "Doctor One", "2030-01-15T07:30:00Z", "completed", 30,
				sql.NullString{String: "Follow-up", Valid: true}, code, primary},
			{2, 1, 1, "Doctor One", "2030-01-15T07:00:00Z", "scheduled", 30, empty, empty, empty},
			{1, 1, 1, "Doctor One", "2030-01-15T06:30:00Z", "completed", 30, empty, code, primary},
		}
		if !slices.Equal(got, want) {
			t.Fatalf("history = %+v, want %+v", got, want)
		}
	})
}

func queryReport(t *testing.T, database *sql.DB, file string, args ...any) *sql.Rows {
	t.Helper()
	query, err := os.ReadFile(filepath.Join("..", "..", "..", "db", "reports", file))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := database.Query(string(query), args...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { rows.Close() })
	return rows
}
