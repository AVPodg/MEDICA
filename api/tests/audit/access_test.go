package audit

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"
)

func applicationRole() string {
	if role := os.Getenv("DB_APP_USER"); role != "" {
		return role
	}
	return "medica_app"
}

func TestApplicationAccess(t *testing.T) {
	if os.Getenv("MEDICA_TEST_POSTGRES") != "1" {
		t.Skip("set MEDICA_TEST_POSTGRES=1, PG* and DB_APP_PASSWORD for a separate empty test database")
	}
	if os.Getenv("DB_APP_PASSWORD") == "" {
		t.Fatal("DB_APP_PASSWORD is required to test a real application-role connection")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	owner, err := sql.Open("postgres", "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { owner.Close() })
	installTestDatabase(t, ctx, owner)

	var installed bool
	if err := owner.QueryRowContext(ctx, "SELECT to_regprocedure('public.book(bigint,bigint,timestamptz,integer,text)') IS NOT NULL").Scan(&installed); err != nil {
		t.Fatal(err)
	}
	if !installed {
		content, err := os.ReadFile("testdata/operations.sql")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := owner.ExecContext(ctx, string(content)); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_, err := owner.Exec(`DROP FUNCTION public.close_visit(bigint,text,jsonb,jsonb);
				DROP FUNCTION public.cancel(bigint);
				DROP FUNCTION public.reschedule(bigint,timestamptz,integer);
				DROP FUNCTION public.register_and_book(varchar,text,date,varchar,bigint,timestamptz,integer,text);
				DROP FUNCTION public.book(bigint,bigint,timestamptz,integer,text);`)
			if err != nil {
				t.Error(err)
			}
		})
		t.Log("using test doubles for missing stages 03/04")
	} else {
		t.Log("using installed booking and clinical operations")
	}
	for i := 0; i < 2; i++ {
		if _, err := owner.ExecContext(ctx, "SELECT public.configure_app_access($1::name)", applicationRole()); err != nil {
			t.Fatal(err)
		}
	}
	quote := func(value string) string {
		return "'" + strings.ReplaceAll(strings.ReplaceAll(value, `\`, `\\`), "'", `\'`) + "'"
	}
	app, err := sql.Open("postgres", "user="+quote(applicationRole())+" password="+quote(os.Getenv("DB_APP_PASSWORD")))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Close() })
	var actualUser, migrationUser string
	if err := app.QueryRowContext(ctx, "SELECT current_user").Scan(&actualUser); err != nil {
		t.Fatal(err)
	}
	if err := owner.QueryRowContext(ctx, "SELECT current_user").Scan(&migrationUser); err != nil {
		t.Fatal(err)
	}
	if actualUser != applicationRole() || actualUser == migrationUser {
		t.Fatalf("expected different real application and migration connections: app=%s, migration=%s", actualUser, migrationUser)
	}

	t.Run("report_views_remain_readable_after_access_refresh", func(t *testing.T) {
		for _, view := range []string{"doctor_schedule", "patient_visit_history"} {
			var id int
			if err := app.QueryRowContext(ctx,
				"SELECT appointment_id FROM public."+view+" WHERE appointment_id=1001").Scan(&id); err != nil {
				t.Fatal(err)
			}
			if id != 1001 {
				t.Fatalf("%s: got appointment %d, want 1001", view, id)
			}
		}
	})
	t.Run("weekly_workload_readable_after_access_refresh", func(t *testing.T) {
		if _, err := owner.ExecContext(ctx, "REFRESH MATERIALIZED VIEW public.weekly_doctor_workload"); err != nil {
			t.Fatal(err)
		}
		var count int
		if err := app.QueryRowContext(ctx, "SELECT count(*) FROM public.weekly_doctor_workload").Scan(&count); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("directory_crud", func(t *testing.T) {
		for _, tc := range []struct{ table, insert, update string }{
			{"specialty", "INSERT INTO public.specialty(name) VALUES ('CRUD specialty') RETURNING specialty_id", "name = 'Updated specialty'"},
			{"patient", "INSERT INTO public.patient(medical_record_number,full_name,birth_date) VALUES ('CRUD-1','CRUD patient','2000-01-01') RETURNING patient_id", "phone = '+70000000000'"},
			{"doctor", "INSERT INTO public.doctor(specialty_id,license_number,full_name) VALUES (1,'CRUD-L1','CRUD doctor') RETURNING doctor_id", "is_active = false"},
			{"diagnosis", "INSERT INTO public.diagnosis(code,name) VALUES ('CRUD-D1','CRUD diagnosis') RETURNING diagnosis_id", "name = 'Updated diagnosis'"},
		} {
			t.Run(tc.table, func(t *testing.T) {
				tx := begin(t, ctx, app)
				var id int64
				if err := tx.QueryRowContext(ctx, tc.insert).Scan(&id); err != nil {
					t.Fatal(err)
				}
				execute(t, ctx, tx, fmt.Sprintf("UPDATE public.%s SET %s WHERE %s_id = %d", tc.table, tc.update, tc.table, id))
				var found bool
				if err := tx.QueryRowContext(ctx, fmt.Sprintf("SELECT EXISTS(SELECT FROM public.%s WHERE %s_id = $1)", tc.table, tc.table), id).Scan(&found); err != nil || !found {
					t.Fatalf("CRUD read: found=%v, error=%v", found, err)
				}
				execute(t, ctx, tx, fmt.Sprintf("DELETE FROM public.%s WHERE %s_id = %d", tc.table, tc.table, id))
			})
		}
	})
	var closedID int64
	t.Run("server_operations_and_audit", func(t *testing.T) {
		tx := begin(t, ctx, app)
		var patientID, bookedID, ignored, diagnosisID int64
		if err := tx.QueryRowContext(ctx, `SELECT * FROM public.register_and_book(
			'ACCESS-1','Access patient','2000-01-01',NULL,1,'2035-01-01 10:00+03',30,'First')`).Scan(&patientID, &bookedID); err != nil {
			t.Fatal(err)
		}
		if err := tx.QueryRowContext(ctx, "SELECT public.reschedule($1, '2035-01-02 10:00+03', 30)", bookedID).Scan(&ignored); err != nil {
			t.Fatal(err)
		}
		if err := tx.QueryRowContext(ctx, "SELECT public.cancel($1)", bookedID).Scan(&ignored); err != nil {
			t.Fatal(err)
		}
		if err := tx.QueryRowContext(ctx, "SELECT public.book($1,1,'2035-01-03 10:00+03',30,'Clinical')", patientID).Scan(&closedID); err != nil {
			t.Fatal(err)
		}
		if err := tx.QueryRowContext(ctx, "INSERT INTO public.diagnosis(code,name) VALUES ('ACCESS-D1','Access diagnosis') RETURNING diagnosis_id").Scan(&diagnosisID); err != nil {
			t.Fatal(err)
		}
		diagnoses := fmt.Sprintf(`[{"diagnosis_id":%d,"is_primary":true}]`, diagnosisID)
		prescriptions := `[{"medication_name":"Access medication","single_dose":1,"dose_unit":"mg","times_per_day":1,"duration_days":7}]`
		if err := tx.QueryRowContext(ctx, "SELECT public.close_visit($1,'Access conclusion',$2::jsonb,$3::jsonb)", closedID, diagnoses, prescriptions).Scan(&ignored); err != nil {
			t.Fatal(err)
		}
		var complete bool
		if err := tx.QueryRowContext(ctx, `SELECT a.status = 'completed' AND c.conclusion_text = 'Access conclusion'
			AND d.is_primary AND p.medication_name = 'Access medication'
			FROM public.appointment a JOIN public.medical_conclusion c USING(appointment_id)
			JOIN public.appointment_diagnosis d USING(appointment_id) JOIN public.prescription p USING(appointment_id)
			WHERE a.appointment_id = $1`, closedID).Scan(&complete); err != nil || !complete {
			t.Fatalf("clinical result: complete=%v, error=%v", complete, err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		var events int
		if err := owner.QueryRowContext(ctx, "SELECT count(*) FROM public.audit_log WHERE table_name = 'appointment' AND row_id = $1", closedID).Scan(&events); err != nil || events != 2 {
			t.Fatalf("expected INSERT and UPDATE audit from app operation: count=%d, error=%v", events, err)
		}
	})
	t.Run("direct_changes_denied", func(t *testing.T) {
		for _, tc := range []struct{ name, statement string }{
			{"insert_appointment", "INSERT INTO public.appointment(patient_id,doctor_id,scheduled_at) VALUES (1,1,'2040-01-01 10:00+03')"},
			{"update_status", fmt.Sprintf("UPDATE public.appointment SET status='scheduled' WHERE appointment_id=%d", closedID)},
			{"delete_appointment", fmt.Sprintf("DELETE FROM public.appointment WHERE appointment_id=%d", closedID)},
			{"insert_conclusion", "INSERT INTO public.medical_conclusion VALUES (1003,'Unauthorized',now())"},
			{"update_conclusion", fmt.Sprintf("UPDATE public.medical_conclusion SET conclusion_text='Unauthorized' WHERE appointment_id=%d", closedID)},
			{"delete_conclusion", fmt.Sprintf("DELETE FROM public.medical_conclusion WHERE appointment_id=%d", closedID)},
			{"insert_diagnosis_link", "INSERT INTO public.appointment_diagnosis VALUES (1003,1,true,NULL)"},
			{"update_diagnosis_link", fmt.Sprintf("UPDATE public.appointment_diagnosis SET is_primary=false WHERE appointment_id=%d", closedID)},
			{"delete_diagnosis_link", fmt.Sprintf("DELETE FROM public.appointment_diagnosis WHERE appointment_id=%d", closedID)},
			{"insert_prescription", "INSERT INTO public.prescription(appointment_id,medication_name,single_dose,dose_unit,times_per_day,duration_days) VALUES (1003,'Unauthorized',1,'mg',1,1)"},
			{"update_prescription", fmt.Sprintf("UPDATE public.prescription SET single_dose=99 WHERE appointment_id=%d", closedID)},
			{"delete_prescription", fmt.Sprintf("DELETE FROM public.prescription WHERE appointment_id=%d", closedID)},
			{"read_audit", "SELECT * FROM public.audit_log"},
			{"forge_audit", "INSERT INTO public.audit_log(table_name,row_id,operation,new_data) VALUES ('appointment',1,'INSERT','{}')"},
			{"update_audit", "UPDATE public.audit_log SET row_id=0"},
			{"delete_audit", "DELETE FROM public.audit_log"},
			{"truncate_audit", "TRUNCATE public.audit_log"},
			{"read_migration_history", "SELECT * FROM public.schema_migrations"},
			{"change_primary_key", "UPDATE public.patient SET patient_id=DEFAULT WHERE patient_id=1"},
			{"insert_explicit_primary_key", "INSERT INTO public.patient(patient_id,medical_record_number,full_name,birth_date) OVERRIDING SYSTEM VALUE VALUES (999,'X','X','2000-01-01')"},
			{"change_audit_sequence", "SELECT setval('public.audit_log_audit_id_seq',1)"},
			{"create_public_table", "CREATE TABLE public.unauthorized(value int)"},
			{"disable_audit_trigger", "ALTER TABLE public.appointment DISABLE TRIGGER appointment_audit_change"},
			{"configure_own_grants", "SELECT public.configure_app_access(current_user::name)"},
			{"assume_migration_role", "SET ROLE " + pq.QuoteIdentifier(migrationUser)},
		} {
			t.Run(tc.name, func(t *testing.T) {
				requirePermissionDenied(t, ctx, app, tc.statement)
			})
		}
	})
	t.Run("linked_directory_delete_restricted", func(t *testing.T) {
		_, err := app.ExecContext(ctx, "DELETE FROM public.doctor WHERE doctor_id=1")
		pgErr, ok := err.(*pq.Error)
		if !ok || pgErr.Code != "23503" {
			t.Fatalf("expected foreign key restriction, got %v", err)
		}
	})
	t.Run("failed_registration_preserves_data_and_audit", func(t *testing.T) {
		before := auditCount(t, ctx, owner)
		_, err := app.ExecContext(ctx, `SELECT * FROM public.register_and_book(
			'ACCESS-ROLLBACK','Rollback patient','2000-01-01',NULL,1,'2030-01-01 10:10+03',30,'Conflict')`)
		pgErr, ok := err.(*pq.Error)
		if !ok || pgErr.Code != "23P01" {
			t.Fatalf("expected interval conflict, got %v", err)
		}
		var found bool
		if err := app.QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM public.patient WHERE medical_record_number='ACCESS-ROLLBACK')").Scan(&found); err != nil || found {
			t.Fatalf("failed registration left a patient: found=%v, error=%v", found, err)
		}
		if auditCount(t, ctx, owner) != before {
			t.Fatal("failed registration changed the audit")
		}
	})
	t.Run("failed_closure_preserves_data_and_audit", func(t *testing.T) {
		before := auditCount(t, ctx, owner)
		beforeRow := snapshot(t, ctx, app, "appointment", 1003)
		_, err := app.ExecContext(ctx, `SELECT public.close_visit(1003, 'Must roll back', '[]',
			'[{"medication_name":"Valid","single_dose":1,"dose_unit":"mg","times_per_day":1,"duration_days":1},
			  {"medication_name":"Invalid","single_dose":0,"dose_unit":"mg","times_per_day":1,"duration_days":1}]')`)
		pgErr, ok := err.(*pq.Error)
		if !ok || pgErr.Code != "23514" {
			t.Fatalf("expected dose constraint violation, got %v", err)
		}
		requireJSON(t, snapshot(t, ctx, app, "appointment", 1003), beforeRow)
		var count int
		if err := app.QueryRowContext(ctx, `SELECT
			(SELECT count(*) FROM public.medical_conclusion WHERE appointment_id=1003)
			+ (SELECT count(*) FROM public.prescription WHERE appointment_id=1003)`).Scan(&count); err != nil || count != 0 {
			t.Fatalf("failed closure left clinical rows: count=%d, error=%v", count, err)
		}
		if auditCount(t, ctx, owner) != before {
			t.Fatal("failed closure changed the audit")
		}
	})
	t.Run("temporary_table_cannot_hijack_operation", func(t *testing.T) {
		tx := begin(t, ctx, app)
		execute(t, ctx, tx, "CREATE TEMP TABLE appointment (LIKE public.appointment)")
		execute(t, ctx, tx, "CREATE TEMP TABLE audit_log (fake integer)")
		execute(t, ctx, tx, "SET LOCAL search_path = pg_temp, public")
		var id int64
		if err := tx.QueryRowContext(ctx, "SELECT public.book(1,1,'2040-02-01 10:00+03',30,'Safe path')").Scan(&id); err != nil {
			t.Fatal(err)
		}
		if snapshot(t, ctx, tx, "appointment", id) == nil {
			t.Fatal("operation did not use the real public table")
		}
		var count int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM pg_temp.appointment").Scan(&count); err != nil || count != 0 {
			t.Fatalf("operation used the temporary table: count=%d, error=%v", count, err)
		}
	})
	t.Run("migration_role_can_apply_ddl_and_private_defaults", func(t *testing.T) {
		tx := begin(t, ctx, owner)
		execute(t, ctx, tx, "CREATE TABLE public.access_ddl_probe(value int)")
		execute(t, ctx, tx, "ALTER TABLE public.access_ddl_probe ADD COLUMN note text")
		execute(t, ctx, tx, "DROP TABLE public.access_ddl_probe")
		execute(t, ctx, tx, "CREATE FUNCTION public.private_access_probe() RETURNS int LANGUAGE sql AS 'SELECT 1'")
		var allowed bool
		if err := tx.QueryRowContext(ctx, "SELECT has_function_privilege($1,'public.private_access_probe()','EXECUTE')", applicationRole()).Scan(&allowed); err != nil || allowed {
			t.Fatalf("new helper unexpectedly executable: allowed=%v, error=%v", allowed, err)
		}
	})
	t.Run("access_down_and_up", func(t *testing.T) {
		tx := begin(t, ctx, owner)
		if _, err := tx.ExecContext(ctx, "SELECT set_config('medica.app_role', $1, true)", applicationRole()); err != nil {
			t.Fatal(err)
		}
		execute(t, ctx, tx, migrationSQL(t, "000010_application_access.down.sql"))
		var allowed bool
		if err := tx.QueryRowContext(ctx, "SELECT has_column_privilege($1,'public.patient','phone','UPDATE')", applicationRole()).Scan(&allowed); err != nil || allowed {
			t.Fatalf("down left a column grant: allowed=%v, error=%v", allowed, err)
		}
		execute(t, ctx, tx, migrationSQL(t, "000010_application_access.up.sql"))
		if err := tx.QueryRowContext(ctx, `SELECT has_column_privilege($1,'public.patient','phone','UPDATE')
			AND NOT has_column_privilege($1,'public.patient','patient_id','UPDATE')
			AND NOT has_table_privilege($1,'public.appointment','UPDATE')`, applicationRole()).Scan(&allowed); err != nil || !allowed {
			t.Fatalf("up did not restore the access policy: correct=%v, error=%v", allowed, err)
		}
	})
}

func requirePermissionDenied(t *testing.T, ctx context.Context, db *sql.DB, statement string) {
	t.Helper()
	_, err := db.ExecContext(ctx, statement)
	pgErr, ok := err.(*pq.Error)
	if !ok || pgErr.Code != "42501" {
		t.Fatalf("expected insufficient_privilege (42501), got %v", err)
	}
}
