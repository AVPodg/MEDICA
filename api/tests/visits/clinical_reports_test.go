package visits

import (
	"slices"
	"testing"
	"time"
)

func TestClinicalReports(t *testing.T) {
	database := newTestSchema(t)
	for _, pattern := range []string{"000001_*.up.sql", "000002_*.up.sql", "000006_*.up.sql"} {
		applyMigrations(t, database, pattern)
	}
	execSQL(t, database, `
        INSERT INTO specialty (name) VALUES ('Therapy'), ('Cardiology');
        INSERT INTO doctor (specialty_id, license_number, full_name)
            VALUES (1, 'D1', 'Doctor One'), (2, 'D2', 'Doctor Two');
        INSERT INTO patient (medical_record_number, full_name, birth_date)
            VALUES ('P1', 'Patient One', '2000-01-01');
        INSERT INTO diagnosis (code, name) VALUES ('D1', 'Primary'), ('D2', 'Other');
        INSERT INTO appointment (patient_id, doctor_id, scheduled_at) VALUES
            (1, 1, '2030-01-15 09:00+03'),
            (1, 1, '2030-01-15 10:00+03'),
            (1, 1, '2030-01-15 11:00+03'),
            (1, 1, '2030-01-16 09:00+03'),
            (1, 2, '2030-01-15 11:30+03'),
            (1, 1, '2030-01-15 12:00+03'),
            (1, 1, '2030-01-15 12:30+03');
        INSERT INTO medical_conclusion (appointment_id, conclusion_text)
            VALUES (1, 'Complete'), (2, 'Complete'), (3, 'Complete'),
                   (4, 'Complete'), (5, 'Complete');
        INSERT INTO appointment_diagnosis (appointment_id, diagnosis_id, is_primary)
            VALUES (1, 1, true), (1, 2, false), (2, 1, true), (2, 2, false),
                   (3, 2, true), (3, 1, false), (4, 1, true), (5, 1, true),
                   (6, 1, true), (7, 1, true);
        INSERT INTO prescription (
            appointment_id, medication_name, single_dose, dose_unit,
            times_per_day, duration_days, instructions
        ) VALUES
            (1, 'Test medication', 1.5, 'mg', 2, 7, 'After meal'),
            (2, 'Other medication', 1, 'mg', 1, 1, NULL),
            (4, 'Test medication', 1, 'mg', 1, 1, NULL),
            (5, 'Test medication', 1, 'mg', 1, 1, NULL);
        UPDATE appointment SET status = 'completed' WHERE appointment_id BETWEEN 1 AND 5;
        UPDATE appointment SET status = 'cancelled' WHERE appointment_id = 7;
    `)
	const from = "2030-01-15 09:00+03"
	const to = "2030-01-16 09:00+03"

	t.Run("primary_diagnoses_at_frequency_threshold", func(t *testing.T) {
		rows := queryReport(t, database, "frequent_primary_diagnoses.sql", 1, from, to, 2)
		type diagnosis struct {
			id         int
			code, name string
			visits     int64
		}
		var actual []diagnosis
		for rows.Next() {
			var diagnosisResult diagnosis
			if err := rows.Scan(&diagnosisResult.id, &diagnosisResult.code, &diagnosisResult.name, &diagnosisResult.visits); err != nil {
				t.Fatal(err)
			}
			actual = append(actual, diagnosisResult)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}

		expected := []diagnosis{{1, "D1", "Primary", 2}}
		if !slices.Equal(actual, expected) {
			t.Fatalf("diagnoses = %+v, want %+v", actual, expected)
		}
	})

	t.Run("prescriptions_by_period_medication_and_specialty", func(t *testing.T) {
		rows := queryReport(t, database, "prescriptions_by_period.sql", 1, from, to, "Test medication")
		type prescription struct {
			id, appointmentID, patientID, doctorID, specialtyID int
			doctor, start, medication, dose, unit               string
			timesPerDay, durationDays                           int
			instructions                                        string
		}
		var actual []prescription
		for rows.Next() {
			var prescriptionResult prescription
			var start time.Time
			if err := rows.Scan(&prescriptionResult.id, &prescriptionResult.appointmentID, &prescriptionResult.patientID,
				&prescriptionResult.doctorID, &prescriptionResult.doctor, &prescriptionResult.specialtyID, &start, &prescriptionResult.medication,
				&prescriptionResult.dose, &prescriptionResult.unit, &prescriptionResult.timesPerDay, &prescriptionResult.durationDays, &prescriptionResult.instructions); err != nil {
				t.Fatal(err)
			}
			prescriptionResult.start = start.UTC().Format(time.RFC3339)
			actual = append(actual, prescriptionResult)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		expected := []prescription{{
			id: 1, appointmentID: 1, patientID: 1, doctorID: 1, specialtyID: 1,
			doctor: "Doctor One", start: "2030-01-15T06:00:00Z",
			medication: "Test medication", dose: "1.50", unit: "mg",
			timesPerDay: 2, durationDays: 7, instructions: "After meal",
		}}
		if !slices.Equal(actual, expected) {
			t.Fatalf("prescriptions = %+v, want %+v", actual, expected)
		}
	})
}
