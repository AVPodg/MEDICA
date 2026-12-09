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
	for _, tc := range []struct {
		name          string
		conclusion    string
		linkDiagnosis bool
	}{
		{name: "missing conclusion"},
		{name: "tab-only conclusion", conclusion: "\t"},
		{name: "diagnosis without a primary", conclusion: "Complete", linkDiagnosis: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := scheduledVisit(t)
			if tc.conclusion != "" {
				execSQL(t, db, insertConclusion, tc.conclusion)
			}
			if tc.linkDiagnosis {
				execSQL(t, db, "INSERT INTO appointment_diagnosis (appointment_id, diagnosis_id) VALUES (1, 1)")
			}

			_, err := db.Exec(completeVisit)
			var pgErr *pq.Error
			if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
				t.Fatalf("complete visit: want SQLSTATE 23514, got %v", err)
			}
			var status string
			if err := db.QueryRow(selectStatus).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "scheduled" {
				t.Fatalf("after rejected completion: got %q, want scheduled", status)
			}
		})
	}
}

func TestCompletionWithPrimaryDiagnosis(t *testing.T) {
	db := scheduledVisit(t)
	execSQL(t, db, insertConclusion, "Complete")
	execSQL(t, db, "INSERT INTO appointment_diagnosis (appointment_id, diagnosis_id, is_primary) VALUES (1, 1, true)")

	var status string
	if err := db.QueryRow(completeVisit + " RETURNING status").Scan(&status); err != nil {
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
			db := scheduledVisit(t)
			if terminal == "completed" {
				execSQL(t, db, insertConclusion, "Complete")
			}
			if _, err := db.Exec(changeStatus, terminal); err != nil {
				t.Fatalf("scheduled -> %s: %v", terminal, err)
			}
			for _, next := range []string{"scheduled", "completed", "cancelled"} {
				if next == terminal {
					continue
				}
				_, err := db.Exec(changeStatus, next)
				var pgErr *pq.Error
				if !errors.As(err, &pgErr) || pgErr.Code != "55000" {
					t.Fatalf("%s -> %s: want SQLSTATE 55000, got %v", terminal, next, err)
				}
			}
			var status string
			if err := db.QueryRow(selectStatus).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != terminal {
				t.Fatalf("after rejected transitions: got %q, want %q", status, terminal)
			}
		})
	}
}

func TestHistoricalCompletionRemainsReadable(t *testing.T) {
	db := newTestSchema(t)
	applyMigrations(t, db, "000001_*.up.sql")
	seedVisit(t, db)
	execSQL(t, db, completeVisit)

	applyMigrations(t, db, "000006_*.up.sql")
	var status string
	err := db.QueryRow(`SELECT status FROM appointment LEFT JOIN medical_conclusion USING (appointment_id)
		WHERE appointment_id = 1 AND conclusion_text IS NULL`).Scan(&status)
	if err != nil {
		t.Fatal(err)
	}
	if status != "completed" {
		t.Fatalf("historical visit after migration: got %q, want completed", status)
	}

	_, err = db.Exec("INSERT INTO appointment (doctor_id, patient_id, scheduled_at, status) VALUES (1, 1, now(), 'completed')")
	var pgErr *pq.Error
	if !errors.As(err, &pgErr) || pgErr.Code != "55000" {
		t.Fatalf("insert completed visit: want SQLSTATE 55000, got %v", err)
	}
}
