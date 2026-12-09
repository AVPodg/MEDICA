package visits

import (
	"context"
	"testing"
	"time"
)

const closeWithRecords = `SELECT close_visit(1, 'Final',
    '[{"diagnosis_id":1,"is_primary":true,"notes":"Primary"}]',
    '[{"medication_name":"A","single_dose":2,"dose_unit":"mg","times_per_day":1,"duration_days":3,"instructions":"Test"}]')`

func TestCloseVisitSavesClinicalRecords(t *testing.T) {
	db := scheduledVisit(t)
	requireQueryValue(t, db, closeWithRecords, "1")
	requireQueryValue(t, db, "SELECT status FROM appointment", "completed")
	requireQueryValue(t, db, "SELECT conclusion_text FROM medical_conclusion", "Final")
	requireQueryValue(t, db, "SELECT notes FROM appointment_diagnosis WHERE diagnosis_id = 1 AND is_primary", "Primary")
	requireQueryValue(t, db, "SELECT instructions FROM prescription WHERE medication_name = 'A' AND single_dose = 2 AND dose_unit = 'mg' AND times_per_day = 1 AND duration_days = 3", "Test")
	_, err := db.Exec(closeWithRecords)
	requireSQLState(t, err, "55000")
}

func TestCloseVisitWithoutClinicalLists(t *testing.T) {
	db := scheduledVisit(t)
	requireQueryValue(t, db, "SELECT close_visit(1, 'Complete')", "1")
	requireQueryValue(t, db, "SELECT count(*) FROM appointment_diagnosis", "0")
	requireQueryValue(t, db, "SELECT count(*) FROM prescription", "0")
}

func TestCloseVisitRejectsCancelledAndMissingVisits(t *testing.T) {
	db := scheduledVisit(t)
	execSQL(t, db, "UPDATE appointment SET status = 'cancelled'")
	for _, id := range []int{1, 99} {
		_, err := db.Exec("SELECT close_visit($1, 'Final')", id)
		requireSQLState(t, err, "55000")
	}
	requireQueryValue(t, db, "SELECT count(*) FROM medical_conclusion", "0")
}

func TestInvalidLastPrescriptionRollsBackClosure(t *testing.T) {
	db := scheduledVisit(t)
	execSQL(t, db, "INSERT INTO medical_conclusion (appointment_id, conclusion_text) VALUES (1, 'Draft')")
	execSQL(t, db, "INSERT INTO appointment_diagnosis (appointment_id, diagnosis_id) VALUES (1, 2)")
	execSQL(t, db, "INSERT INTO prescription (appointment_id, medication_name, single_dose, dose_unit, times_per_day, duration_days) VALUES (1, 'Existing', 1, 'mg', 1, 1)")

	_, err := db.Exec(`SELECT close_visit(1, 'Final', '[{"diagnosis_id":1,"is_primary":true}]',
		'[{"medication_name":"A","single_dose":1,"dose_unit":"mg","times_per_day":1,"duration_days":1},
		  {"medication_name":"B","single_dose":0,"dose_unit":"mg","times_per_day":1,"duration_days":1}]')`)
	requireSQLState(t, err, "23514")
	requireQueryValue(t, db, "SELECT status FROM appointment", "scheduled")
	requireQueryValue(t, db, "SELECT conclusion_text FROM medical_conclusion", "Draft")
	requireQueryValue(t, db, "SELECT array_agg(diagnosis_id) FROM appointment_diagnosis", "{2}")
	requireQueryValue(t, db, "SELECT array_agg(medication_name) FROM prescription", "{Existing}")
}

func TestConcurrentClosureWaitsForFirstTransaction(t *testing.T) {
	db := scheduledVisit(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	first, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Rollback()
	if _, err := first.ExecContext(ctx, closeWithRecords); err != nil {
		t.Fatal(err)
	}

	second, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	var secondPID int
	if err := second.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&secondPID); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() {
		_, err := second.ExecContext(ctx, closeWithRecords)
		result <- err
	}()

	for {
		var blocked bool
		err := first.QueryRowContext(ctx, "SELECT pg_backend_pid() = ANY(pg_blocking_pids($1))", secondPID).Scan(&blocked)
		if err != nil {
			t.Fatal(err)
		}
		if blocked {
			break
		}
		select {
		case err := <-result:
			t.Fatalf("second close returned before first commit: %v", err)
		case <-time.After(10 * time.Millisecond):
		}
	}
	if err := first.Commit(); err != nil {
		t.Fatal(err)
	}
	requireSQLState(t, <-result, "55000")
	requireQueryValue(t, db, "SELECT count(*) FROM medical_conclusion", "1")
	requireQueryValue(t, db, "SELECT count(*) FROM prescription", "1")
}
