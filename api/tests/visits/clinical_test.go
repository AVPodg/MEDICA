package visits

import "testing"

func TestDiagnosisLinks(t *testing.T) {
	db := scheduledVisit(t)
	const link = "INSERT INTO appointment_diagnosis (appointment_id, diagnosis_id, is_primary) VALUES ($1, $2, $3)"
	execSQL(t, db, link, 1, 1, true)

	for _, tc := range []struct {
		name             string
		visit, diagnosis int
		primary          bool
		code             string
	}{
		{"duplicate diagnosis", 1, 1, false, "23505"},
		{"second primary", 1, 2, true, "23505"},
		{"unknown diagnosis", 1, 99, false, "23503"},
		{"unknown visit", 99, 2, false, "23503"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := db.Exec(link, tc.visit, tc.diagnosis, tc.primary)
			requireSQLState(t, err, tc.code)
		})
	}
	execSQL(t, db, link, 1, 2, false)
	requireQueryValue(t, db, "SELECT count(*) FROM appointment_diagnosis", "2")
}

func TestPrescriptionValues(t *testing.T) {
	db := scheduledVisit(t)
	const prescribe = `INSERT INTO prescription
		(appointment_id, medication_name, single_dose, dose_unit, times_per_day, duration_days)
		VALUES (1, $1, $2, $3, $4, $5)`
	execSQL(t, db, prescribe, "A", "0.01", "mg", 1, 1)
	execSQL(t, db, prescribe, "B", "1", "ml", 12, 365)

	for _, tc := range []struct {
		name, medication, dose, unit string
		frequency, days              int
	}{
		{"blank medication", " \t", "1", "mg", 1, 1},
		{"zero dose", "A", "0", "mg", 1, 1},
		{"negative dose", "A", "-1", "mg", 1, 1},
		{"non-numeric dose", "A", "NaN", "mg", 1, 1},
		{"empty unit", "A", "1", "", 1, 1},
		{"blank unit", "A", "1", "\n", 1, 1},
		{"zero frequency", "A", "1", "mg", 0, 1},
		{"frequency above maximum", "A", "1", "mg", 13, 1},
		{"zero days", "A", "1", "mg", 1, 0},
		{"course above maximum", "A", "1", "mg", 1, 366},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := db.Exec(prescribe, tc.medication, tc.dose, tc.unit, tc.frequency, tc.days)
			requireSQLState(t, err, "23514")
		})
	}
	requireQueryValue(t, db, "SELECT count(*) FROM prescription", "2")
}
