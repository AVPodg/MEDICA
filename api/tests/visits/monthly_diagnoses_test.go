package visits

import (
	"database/sql"
	"slices"
	"testing"
	"time"
)

func TestMonthlyDiagnosisDynamics(t *testing.T) {
	database := newTestSchema(t)
	for _, migrationPattern := range []string{"000001_*.up.sql", "000002_*.up.sql", "000006_*.up.sql"} {
		applyMigrations(t, database, migrationPattern)
	}
	execSQL(t, database, `
        INSERT INTO specialty (name) VALUES ('Therapy'), ('Cardiology');
        INSERT INTO doctor (specialty_id, license_number, full_name)
            VALUES (1, 'D1', 'Doctor One'), (2, 'D2', 'Doctor Two');
        INSERT INTO patient (medical_record_number, full_name, birth_date)
            VALUES ('P1', 'Patient One', '2000-01-01');
        INSERT INTO diagnosis (code, name) VALUES ('D1', 'Primary'), ('D2', 'Other');
        INSERT INTO appointment (patient_id, doctor_id, scheduled_at) VALUES
            (1, 1, '2029-12-31 21:30+00'),
            (1, 1, '2030-01-20 09:00+03'),
            (1, 1, '2030-02-10 09:00+03'),
            (1, 1, '2030-03-01 09:00+03'),
            (1, 1, '2030-03-20 09:00+03'),
            (1, 1, '2030-03-20 10:00+03'),
            (1, 1, '2030-03-21 09:00+03'),
            (1, 2, '2030-01-21 09:00+03'),
            (1, 1, '2030-04-01 09:00+03');
        INSERT INTO medical_conclusion (appointment_id, conclusion_text)
            VALUES (1, 'Complete'), (2, 'Complete'), (3, 'Complete'),
                   (4, 'Complete'), (5, 'Complete'), (6, 'Complete'),
                   (8, 'Complete'), (9, 'Complete');
        INSERT INTO appointment_diagnosis (appointment_id, diagnosis_id, is_primary)
            VALUES (1, 1, true), (2, 1, true), (3, 2, true), (3, 1, false),
                   (4, 1, true), (5, 1, true), (6, 1, true), (7, 1, true),
                   (8, 1, true), (9, 1, true);
        UPDATE appointment SET status = 'completed' WHERE appointment_id <> 7;
        UPDATE appointment SET status = 'cancelled' WHERE appointment_id = 7;
    `)

	type monthlyDiagnosis struct {
		month       string
		diagnosisID int
		code, name  string
		visits      int64
		change      sql.NullInt64
	}
	checkReport := func(t *testing.T, startsAt, endsAt string, expected []monthlyDiagnosis) {
		t.Helper()
		rows := queryReport(t, database, "monthly_diagnosis_dynamics.sql", 1, startsAt, endsAt)
		var actual []monthlyDiagnosis
		for rows.Next() {
			var result monthlyDiagnosis
			var month time.Time
			if err := rows.Scan(&month, &result.diagnosisID, &result.code,
				&result.name, &result.visits, &result.change); err != nil {
				t.Fatal(err)
			}
			result.month = month.Format("2006-01-02")
			actual = append(actual, result)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(actual, expected) {
			t.Fatalf("monthly diagnoses = %+v, want %+v", actual, expected)
		}
	}

	t.Run("counts_zero_month_and_changes", func(t *testing.T) {
		checkReport(t, "2030-01-01 00:00+03", "2030-04-01 00:00+03", []monthlyDiagnosis{
			{"2030-01-01", 1, "D1", "Primary", 2, sql.NullInt64{}},
			{"2030-02-01", 1, "D1", "Primary", 0, sql.NullInt64{Int64: -2, Valid: true}},
			{"2030-03-01", 1, "D1", "Primary", 3, sql.NullInt64{Int64: 3, Valid: true}},
			{"2030-01-01", 2, "D2", "Other", 0, sql.NullInt64{}},
			{"2030-02-01", 2, "D2", "Other", 1, sql.NullInt64{Int64: 1, Valid: true}},
			{"2030-03-01", 2, "D2", "Other", 0, sql.NullInt64{Int64: -1, Valid: true}},
		})
	})
	t.Run("partial_month_period", func(t *testing.T) {
		checkReport(t, "2030-01-15 00:00+03", "2030-03-15 00:00+03", []monthlyDiagnosis{
			{"2030-01-01", 1, "D1", "Primary", 1, sql.NullInt64{}},
			{"2030-02-01", 1, "D1", "Primary", 0, sql.NullInt64{Int64: -1, Valid: true}},
			{"2030-03-01", 1, "D1", "Primary", 1, sql.NullInt64{Int64: 1, Valid: true}},
			{"2030-01-01", 2, "D2", "Other", 0, sql.NullInt64{}},
			{"2030-02-01", 2, "D2", "Other", 1, sql.NullInt64{Int64: 1, Valid: true}},
			{"2030-03-01", 2, "D2", "Other", 0, sql.NullInt64{Int64: -1, Valid: true}},
		})
	})
}
