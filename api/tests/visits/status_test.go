package visits

import "testing"

const completeVisit = "UPDATE appointment SET status = 'completed' WHERE appointment_id = 1"
const addConclusion = "INSERT INTO medical_conclusion (appointment_id, conclusion_text) VALUES (1, 'Complete')"

func TestCompletionRequiresConclusionAndPrimaryDiagnosis(t *testing.T) {
	db := scheduledVisit(t)
	_, err := db.Exec(completeVisit)
	requireSQLState(t, err, "23514")
	execSQL(t, db, "INSERT INTO medical_conclusion (appointment_id, conclusion_text) VALUES (1, E'\\t')")
	_, err = db.Exec(completeVisit)
	requireSQLState(t, err, "23514")

	execSQL(t, db, "UPDATE medical_conclusion SET conclusion_text = 'Complete'")
	execSQL(t, db, "INSERT INTO appointment_diagnosis (appointment_id, diagnosis_id) VALUES (1, 1)")
	_, err = db.Exec(completeVisit)
	requireSQLState(t, err, "23514")
	requireQueryValue(t, db, "SELECT status FROM appointment", "scheduled")

	execSQL(t, db, "UPDATE appointment_diagnosis SET is_primary = true")
	execSQL(t, db, completeVisit)
	requireQueryValue(t, db, "SELECT status FROM appointment", "completed")
}

func TestTerminalStatusesCannotChange(t *testing.T) {
	for _, terminal := range []string{"completed", "cancelled"} {
		t.Run(terminal, func(t *testing.T) {
			db := scheduledVisit(t)
			if terminal == "completed" {
				execSQL(t, db, addConclusion)
			}
			execSQL(t, db, "UPDATE appointment SET status = $1", terminal)
			for _, next := range []string{"scheduled", "completed", "cancelled"} {
				if next != terminal {
					_, err := db.Exec("UPDATE appointment SET status = $1", next)
					requireSQLState(t, err, "55000")
				}
			}
		})
	}
}

func TestHistoricalCompletionRemainsReadable(t *testing.T) {
	db := newDatabase(t)
	applyMigrations(t, db, "000001_*.up.sql")
	seedVisit(t, db)
	execSQL(t, db, completeVisit)
	applyMigrations(t, db, "000006_*.up.sql")
	requireQueryValue(t, db, "SELECT status FROM appointment LEFT JOIN medical_conclusion USING (appointment_id) WHERE conclusion_text IS NULL", "completed")
	_, err := db.Exec("INSERT INTO appointment (doctor_id, patient_id, scheduled_at, status) VALUES (1, 1, now(), 'completed')")
	requireSQLState(t, err, "55000")
}
