package visits

import (
	"errors"
	"testing"

	"github.com/lib/pq"
)

const completeVisit = "UPDATE appointment SET status = 'completed' WHERE appointment_id = 1"
const insertConclusion = "INSERT INTO medical_conclusion (appointment_id, conclusion_text) VALUES (1, $1)"
const selectStatus = "SELECT status FROM appointment WHERE appointment_id = 1"

func TestCompletionRejectsIncompleteVisit(t *testing.T) {
	for _, testCase := range []struct {
		name          string
		conclusion    string
		linkDiagnosis bool
	}{
		{name: "missing conclusion"},
		{name: "tab-only conclusion", conclusion: "\t"},
		{name: "diagnosis without a primary", conclusion: "Complete", linkDiagnosis: true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			database := scheduledVisit(t)
			if testCase.conclusion != "" {
				execSQL(t, database, insertConclusion, testCase.conclusion)
			}
			if testCase.linkDiagnosis {
				execSQL(t, database, "INSERT INTO appointment_diagnosis (appointment_id, diagnosis_id) VALUES (1, 1)")
			}

			_, err := database.Exec(completeVisit)
			var databaseError *pq.Error
			if !errors.As(err, &databaseError) || databaseError.Code != "23514" {
				t.Fatalf("complete visit: want SQLSTATE 23514, got %v", err)
			}
			var status string
			if err := database.QueryRow(selectStatus).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "scheduled" {
				t.Fatalf("after rejected completion: got %q, want scheduled", status)
			}
		})
	}
}

func TestCompletionWithPrimaryDiagnosis(t *testing.T) {
	database := scheduledVisit(t)
	execSQL(t, database, insertConclusion, "Complete")
	execSQL(t, database, "INSERT INTO appointment_diagnosis (appointment_id, diagnosis_id, is_primary) VALUES (1, 1, true)")

	var status string
	if err := database.QueryRow(completeVisit + " RETURNING status").Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "completed" {
		t.Fatalf("after completion: got %q, want completed", status)
	}
}

func TestTerminalStatusesCannotChange(t *testing.T) {
	const changeStatus = "UPDATE appointment SET status = $1 WHERE appointment_id = 1"
	for _, terminal := range []string{"completed", "cancelled"} {
		t.Run(terminal, func(t *testing.T) {
			database := scheduledVisit(t)
			if terminal == "completed" {
				execSQL(t, database, insertConclusion, "Complete")
			}
			if _, err := database.Exec(changeStatus, terminal); err != nil {
				t.Fatalf("scheduled -> %s: %v", terminal, err)
			}
			for _, next := range []string{"scheduled", "completed", "cancelled"} {
				if next == terminal {
					continue
				}
				_, err := database.Exec(changeStatus, next)
				var databaseError *pq.Error
				if !errors.As(err, &databaseError) || databaseError.Code != "55000" {
					t.Fatalf("%s -> %s: want SQLSTATE 55000, got %v", terminal, next, err)
				}
			}
			var status string
			if err := database.QueryRow(selectStatus).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != terminal {
				t.Fatalf("after rejected transitions: got %q, want %q", status, terminal)
			}
		})
	}
}

func TestHistoricalCompletionRemainsReadable(t *testing.T) {
	database := newTestSchema(t)
	applyMigrations(t, database, "000001_*.up.sql")
	seedVisit(t, database)
	execSQL(t, database, completeVisit)

	applyMigrations(t, database, "000006_*.up.sql")
	var status string
	err := database.QueryRow(`SELECT status FROM appointment LEFT JOIN medical_conclusion USING (appointment_id)
		WHERE appointment_id = 1 AND conclusion_text IS NULL`).Scan(&status)
	if err != nil {
		t.Fatal(err)
	}
	if status != "completed" {
		t.Fatalf("historical visit after migration: got %q, want completed", status)
	}

	_, err = database.Exec("INSERT INTO appointment (doctor_id, patient_id, scheduled_at, status) VALUES (1, 1, now(), 'completed')")
	var databaseError *pq.Error
	if !errors.As(err, &databaseError) || databaseError.Code != "55000" {
		t.Fatalf("insert completed visit: want SQLSTATE 55000, got %v", err)
	}
}
