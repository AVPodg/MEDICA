package audit

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"
)

func transactionDatabase(t *testing.T) (context.Context, *sql.DB) {
	t.Helper()
	if testing.Short() || os.Getenv("MEDICA_TEST_POSTGRES") != "1" {
		t.Skip("set MEDICA_TEST_POSTGRES=1 and PG* for a separate empty test database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	database, err := sql.Open("postgres", "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	installTestDatabase(t, ctx, database)
	return ctx, database
}

func TestStage09ConcurrentBooking(t *testing.T) {
	for _, resource := range []string{"doctor", "patient"} {
		for _, commitFirst := range []bool{true, false} {
			outcome := "rollback"
			if commitFirst {
				outcome = "commit"
			}
			t.Run(resource+"/"+outcome, func(t *testing.T) {
				ctx, database := transactionDatabase(t)
				first := begin(t, ctx, database)
				second := begin(t, ctx, database)
				execute(t, ctx, first, "SET TRANSACTION ISOLATION LEVEL READ COMMITTED")
				execute(t, ctx, second, "SET TRANSACTION ISOLATION LEVEL READ COMMITTED")
				var firstPID, secondPID int
				if err := first.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&firstPID); err != nil {
					t.Fatal(err)
				}
				if err := second.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&secondPID); err != nil {
					t.Fatal(err)
				}
				if firstPID == secondPID {
					t.Fatal("two independent PostgreSQL sessions are required")
				}
				var firstID int64
				if err := first.QueryRowContext(ctx, "SELECT book(1, 1, '2030-01-15 10:00+03', 30, 'First session')").Scan(&firstID); err != nil {
					t.Fatal(err)
				}
				var visibleAppointments int
				if err := second.QueryRowContext(ctx, `SELECT count(*) FROM appointment
                    WHERE scheduled_at >= '2030-01-15 10:00+03' AND scheduled_at < '2030-01-15 11:00+03'`).Scan(&visibleAppointments); err != nil {
					t.Fatal(err)
				}
				if visibleAppointments != 0 {
					t.Fatal("second session unexpectedly sees an uncommitted booking")
				}
				t.Log("READ COMMITTED precheck sees zero bookings while the first session already holds the slot")
				patientID, doctorID := 2, 1
				if resource == "patient" {
					patientID, doctorID = 1, 2
				}
				finished := make(chan error, 1)
				go func() {
					var id int64
					err := second.QueryRowContext(ctx,
						"SELECT book($1, $2, '2030-01-15 10:15+03', 30, 'Second session')", patientID, doctorID).Scan(&id)
					if err == nil {
						err = second.Commit()
					}
					finished <- err
				}()
				waitForBookingLock(t, ctx, database, firstPID, secondPID)
				t.Logf("independent sessions %d and %d: second waits for first", firstPID, secondPID)
				var err error
				if commitFirst {
					err = first.Commit()
				} else {
					err = first.Rollback()
				}
				if err != nil {
					t.Fatal(err)
				}
				select {
				case err = <-finished:
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				}
				if commitFirst {
					requireSQLState(t, err, "23P01", "appointment_"+resource+"_no_overlap")
				} else if err != nil {
					t.Fatal(err)
				}
				second.Rollback()
				var count, auditRows int
				var complaint string
				if err := database.QueryRowContext(ctx, `SELECT count(*), min(complaint)
                    FROM appointment WHERE scheduled_at::date = '2030-01-15'`).Scan(&count, &complaint); err != nil {
					t.Fatal(err)
				}
				if err := database.QueryRowContext(ctx, `SELECT count(*) FROM audit_log
                    WHERE table_name = 'appointment' AND new_data->>'complaint' IN ('First session', 'Second session')`).Scan(&auditRows); err != nil {
					t.Fatal(err)
				}
				winner := "Second session"
				if commitFirst {
					winner = "First session"
				}
				if count != 1 || auditRows != 1 || complaint != winner {
					t.Fatalf("appointments=%d, audit=%d, winner=%q; want one row from %q", count, auditRows, complaint, winner)
				}
				t.Logf("first %s: saved one appointment and one audit event; winner=%s", outcome, winner)
			})
		}
	}
}

func waitForBookingLock(t *testing.T, ctx context.Context, database *sql.DB, firstPID, secondPID int) {
	t.Helper()
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for {
		var blocked bool
		if err := database.QueryRowContext(ctx, "SELECT $1::integer = ANY(pg_blocking_pids($2))", firstPID, secondPID).Scan(&blocked); err != nil {
			t.Fatal(err)
		}
		if blocked {
			return
		}
		select {
		case <-tick.C:
		case <-deadline.C:
			t.Fatal("second session did not wait for the first transaction")
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}

func requireSQLState(t *testing.T, err error, code, constraint string) {
	t.Helper()
	var databaseError *pq.Error
	if !errors.As(err, &databaseError) || string(databaseError.Code) != code || databaseError.Constraint != constraint {
		t.Fatalf("want SQLSTATE %s, constraint %s; got %v", code, constraint, err)
	}
	t.Logf("controlled error: SQLSTATE %s, constraint %s", code, constraint)
}

func transactionSnapshot(t *testing.T, ctx context.Context, database *sql.DB) map[string]string {
	t.Helper()
	result := map[string]string{}
	for _, table := range []string{"specialty", "patient", "doctor", "diagnosis", "appointment", "appointment_diagnosis", "prescription", "medical_conclusion", "audit_log"} {
		var rows string
		query := "SELECT coalesce(jsonb_agg(to_jsonb(row) ORDER BY to_jsonb(row)::text), '[]'::jsonb)::text FROM " + pq.QuoteIdentifier(table) + " AS row"
		if err := database.QueryRowContext(ctx, query).Scan(&rows); err != nil {
			t.Fatal(err)
		}
		result[table] = rows
	}
	return result
}

func TestStage09AtomicOperations(t *testing.T) {
	ctx, database := transactionDatabase(t)
	if _, err := database.ExecContext(ctx, "INSERT INTO diagnosis (code, name) VALUES ('STAGE09', 'Control diagnosis')"); err != nil {
		t.Fatal(err)
	}
	before := transactionSnapshot(t, ctx, database)
	var patientID, appointmentID int64
	const registration = `SELECT patient_id, appointment_id FROM register_and_book(
        'STAGE09-NEW', 'Control patient', '2000-01-01', NULL, 1, $1, 30, 'Stage09')`
	err := database.QueryRowContext(ctx, registration, "2030-01-01 10:15+03").Scan(&patientID, &appointmentID)
	requireSQLState(t, err, "23P01", "appointment_doctor_no_overlap")
	if !reflect.DeepEqual(before, transactionSnapshot(t, ctx, database)) {
		t.Fatal("failed registration changed domain rows or audit")
	}
	t.Log("registration error: all eight tables and audit unchanged")
	if err := database.QueryRowContext(ctx, registration, "2030-01-15 11:00+03").Scan(&patientID, &appointmentID); err != nil {
		t.Fatal(err)
	}
	var linkedPatient int64
	if err := database.QueryRowContext(ctx, "SELECT patient_id FROM appointment WHERE appointment_id = $1", appointmentID).Scan(&linkedPatient); err != nil || linkedPatient != patientID {
		t.Fatalf("registration did not save both linked records: patient=%d, error=%v", linkedPatient, err)
	}
	t.Log("registration success: patient and first appointment saved together")
	before = transactionSnapshot(t, ctx, database)
	const diagnoses = `[{"diagnosis_id":1,"is_primary":true}]`
	const prescriptions = `[
        {"medication_name":"First","single_dose":1,"dose_unit":"mg","times_per_day":1,"duration_days":1},
        {"medication_name":"Last","single_dose":0,"dose_unit":"mg","times_per_day":1,"duration_days":1}
    ]`
	_, err = database.ExecContext(ctx, "SELECT close_visit($1, 'Control conclusion', $2::jsonb, $3::jsonb)", appointmentID, diagnoses, prescriptions)
	requireSQLState(t, err, "23514", "prescription_dose_positive_ck")
	if !reflect.DeepEqual(before, transactionSnapshot(t, ctx, database)) {
		t.Fatal("failed closure changed clinical rows, status or audit")
	}
	t.Log("last prescription error: conclusion, diagnoses, prescriptions, status and audit rolled back")
	validPrescriptions := strings.Replace(prescriptions, `"single_dose":0`, `"single_dose":2`, 1)
	if _, err := database.ExecContext(ctx, "SELECT close_visit($1, 'Control conclusion', $2::jsonb, $3::jsonb)", appointmentID, diagnoses, validPrescriptions); err != nil {
		t.Fatal(err)
	}
	var status, conclusion string
	var diagnosisCount, prescriptionCount int
	if err := database.QueryRowContext(ctx, `SELECT status, conclusion_text,
        (SELECT count(*) FROM appointment_diagnosis WHERE appointment_id = $1),
        (SELECT count(*) FROM prescription WHERE appointment_id = $1)
        FROM appointment JOIN medical_conclusion USING (appointment_id) WHERE appointment_id = $1`, appointmentID).
		Scan(&status, &conclusion, &diagnosisCount, &prescriptionCount); err != nil {
		t.Fatal(err)
	}
	if status != "completed" || conclusion != "Control conclusion" || diagnosisCount != 1 || prescriptionCount != 2 {
		t.Fatalf("incomplete closure: status=%s, conclusion=%s, diagnoses=%d, prescriptions=%d", status, conclusion, diagnosisCount, prescriptionCount)
	}
	t.Log("closure success: completed, conclusion, primary diagnosis and two prescriptions saved together")
}
