package visits

import (
	"slices"
	"testing"
	"time"
)

func TestFollowupReports(t *testing.T) {
	database := newTestSchema(t)
	applyMigrations(t, database, "000001_*.up.sql")
	execSQL(t, database, `
        INSERT INTO specialty (name) VALUES ('Therapy');
        INSERT INTO doctor (specialty_id, license_number, full_name)
            VALUES (1, 'D1', 'Doctor One');
        INSERT INTO patient (medical_record_number, full_name, birth_date)
            VALUES ('P1', 'Patient One', '2000-01-01'),
                   ('P2', 'Patient Two', '2000-01-02'),
                   ('P3', 'Patient Three', '2000-01-03');
        INSERT INTO appointment (patient_id, doctor_id, scheduled_at, status)
            VALUES (1, 1, '2030-01-01 09:00+03', 'completed'),
                   (1, 1, '2030-01-02 09:00+03', 'completed'),
                   (2, 1, '2030-01-03 09:00+03', 'completed');
        INSERT INTO medical_conclusion (appointment_id, conclusion_text)
            VALUES (2, 'Conclusion One'), (3, 'Conclusion Two');
    `)
	for _, pattern := range []string{"000002_*.up.sql", "000006_*.up.sql"} {
		applyMigrations(t, database, pattern)
	}
	execSQL(t, database, `
        INSERT INTO appointment (patient_id, doctor_id, scheduled_at)
            VALUES (1, 1, '2030-01-16 09:00+03'),
                   (2, 1, '2030-01-17 09:00+03'),
                   (3, 1, '2030-01-18 09:00+03');
        UPDATE appointment SET status = 'cancelled' WHERE appointment_id = 4;
    `)

	t.Run("patients_without_upcoming_appointments", func(t *testing.T) {
		rows := queryReport(t, database, "patients_without_upcoming_appointments.sql", "2030-01-15 12:00+03")
		type patient struct {
			id           int
			number, name string
		}
		var actual []patient
		for rows.Next() {
			var patientResult patient
			if err := rows.Scan(&patientResult.id, &patientResult.number, &patientResult.name); err != nil {
				t.Fatal(err)
			}
			actual = append(actual, patientResult)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}

		expected := []patient{{1, "P1", "Patient One"}}
		if !slices.Equal(actual, expected) {
			t.Fatalf("patients = %+v, want %+v", actual, expected)
		}
	})

	t.Run("completed_appointments_without_conclusion", func(t *testing.T) {
		rows := queryReport(t, database, "completed_appointments_without_conclusion.sql")
		type visit struct {
			id, patientID, doctorID int
			start                   string
		}
		var actual []visit
		for rows.Next() {
			var visitResult visit
			var start time.Time
			if err := rows.Scan(&visitResult.id, &visitResult.patientID, &visitResult.doctorID, &start); err != nil {
				t.Fatal(err)
			}
			visitResult.start = start.UTC().Format(time.RFC3339)
			actual = append(actual, visitResult)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}

		expected := []visit{{1, 1, 1, "2030-01-01T06:00:00Z"}}
		if !slices.Equal(actual, expected) {
			t.Fatalf("appointments = %+v, want %+v", actual, expected)
		}
	})
}
