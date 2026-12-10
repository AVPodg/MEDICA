package directory

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"reflect"
	"testing"
)

type clinicalTestStore interface {
	Store
	BookingStore
	ClinicalStore
}

func clinicalDatabase(t *testing.T) *sql.DB {
	t.Helper()
	database := directoryTestDatabase(t, "000001_init_schema.up.sql", "000002_prevent_appointment_overlap.up.sql")
	_, err := database.Exec(`
  INSERT INTO specialty(name) VALUES ('Therapy'),('Other');
  INSERT INTO doctor(specialty_id,license_number,full_name) VALUES (1,'D1','Doctor'),(2,'D2','Other Doctor');
  INSERT INTO patient(medical_record_number,full_name,birth_date) VALUES ('P1','Patient','2000-01-01');
  INSERT INTO diagnosis(code,name) VALUES ('J06.9','Diagnosis');
  INSERT INTO appointment(patient_id,doctor_id,scheduled_at,status) VALUES (1,1,'2020-01-01T10:00:00+03:00','completed');`)
	if err != nil {
		t.Fatal(err)
	}
	for _, filename := range []string{
		"000003_book_appointment.up.sql", "000004_register_and_book.up.sql", "000005_manage_appointment.up.sql",
		"000006_appointment_status.up.sql", "000007_prescription_values.up.sql", "000008_close_visit.up.sql",
		"000011_visit_reports.up.sql", "000013_weekly_doctor_workload.up.sql",
	} {
		content, err := os.ReadFile("../../../migrations/" + filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := database.Exec(string(content)); err != nil {
			t.Fatal(err)
		}
	}
	return database
}

func TestClinicalContract(t *testing.T) {
	t.Run("memory", func(t *testing.T) {
		store := NewMemoryStore()
		ctx := context.Background()
		store.CreateSpecialty(ctx, Specialty{Name: "Therapy"})
		store.CreateDoctor(ctx, Doctor{FullName: "Doctor", LicenseNumber: "D1", SpecialtyID: 1, Active: true})
		store.CreatePatient(ctx, Patient{RecordNumber: "P1", FullName: "Patient", BirthDate: "2000-01-01"})
		store.CreateDiagnosis(ctx, Diagnosis{Code: "J06.9", Name: "Diagnosis"})
		store.nextAppointmentID = 1
		store.appointments[1] = Appointment{ID: 1, PatientID: 1, DoctorID: 1, ScheduledAt: "2020-01-01T10:00:00+03:00", Duration: 30, Status: "completed"}
		checkClinicalContract(t, store)
	})
	t.Run("postgres", func(t *testing.T) {
		database := clinicalDatabase(t)
		store := NewPostgresStore(database)
		checkClinicalContract(t, store)
		mux := http.NewServeMux()
		RegisterAppointments(mux, store)
		RegisterClinical(mux, store)
		created := requestJSON(t, mux, "POST", "/appointments", `{"patientId":1,"doctorId":1,"scheduledAt":"2032-01-01T10:00:00Z","duration":30}`, 201)
		path := fmt.Sprintf("/appointments/%.0f", created["id"])
		_, err := database.Exec(`
   CREATE FUNCTION fail_last_prescription() RETURNS trigger LANGUAGE plpgsql AS $$
   BEGIN
    IF NEW.medication_name='FAIL' THEN RAISE EXCEPTION 'controlled failure' USING ERRCODE='23514'; END IF;
    RETURN NEW;
   END; $$;
   CREATE TRIGGER fail_last BEFORE INSERT ON prescription FOR EACH ROW EXECUTE FUNCTION fail_last_prescription();`)
		if err != nil {
			t.Fatal(err)
		}
		body := `{"conclusion":"Rollback","diagnoses":[{"diagnosisId":1,"primary":true}],"prescriptions":[{"medication":"OK","dose":1,"unit":"mg","timesPerDay":1,"days":1},{"medication":"FAIL","dose":1,"unit":"mg","timesPerDay":1,"days":1}]}`
		requestJSON(t, mux, "POST", path+"/close", body, 422)
		appointment := requestJSON(t, mux, "GET", path, "", 200)
		if appointment["status"] != "scheduled" || appointment["result"] != nil {
			t.Fatal("partial closure survived", appointment)
		}
	})
}

func checkClinicalContract(t *testing.T, store clinicalTestStore) {
	t.Helper()
	mux := http.NewServeMux()
	Register(mux, store)
	RegisterAppointments(mux, store)
	RegisterClinical(mux, store)
	legacy := requestJSON(t, mux, "GET", "/appointments/1", "", 200)
	if legacy["status"] != "completed" || legacy["result"] != nil {
		t.Fatal(legacy)
	}
	created := requestJSON(t, mux, "POST", "/appointments", `{"patientId":1,"doctorId":1,"scheduledAt":"2031-01-01T10:00:00Z","duration":30}`, 201)
	path := fmt.Sprintf("/appointments/%.0f", created["id"])
	for _, body := range []string{
		`{"conclusion":" ","diagnoses":[],"prescriptions":[]}`,
		`{"conclusion":"Done","diagnoses":[{"diagnosisId":1}],"prescriptions":[]}`,
		`{"conclusion":"Done","diagnoses":[{"diagnosisId":1,"primary":true},{"diagnosisId":1,"primary":false}],"prescriptions":[]}`,
		`{"conclusion":"Done","diagnoses":[],"prescriptions":[{"medication":"M","dose":0,"unit":"mg","timesPerDay":1,"days":1}]}`,
	} {
		requestJSON(t, mux, "POST", path+"/close", body, 422)
	}
	requestJSON(t, mux, "POST", path+"/close", `{"conclusion":"Rollback","diagnoses":[{"diagnosisId":999,"primary":true}],"prescriptions":[]}`, 404)
	before := requestJSON(t, mux, "GET", path, "", 200)
	if before["status"] != "scheduled" || before["result"] != nil {
		t.Fatal(before)
	}
	body := `{"conclusion":"Done","diagnoses":[{"diagnosisId":1,"primary":true,"note":"Primary"}],"prescriptions":[{"medication":"M","dose":0.29,"unit":"mg","timesPerDay":2,"days":5,"instructions":"After meal"}]}`
	closed := requestJSON(t, mux, "POST", path+"/close", body, 200)
	result := closed["result"].(map[string]any)
	if closed["status"] != "completed" || result["conclusion"] != "Done" || len(result["diagnoses"].([]any)) != 1 || len(result["prescriptions"].([]any)) != 1 {
		t.Fatal(closed)
	}
	if !reflect.DeepEqual(closed, requestJSON(t, mux, "GET", path, "", 200)) {
		t.Fatal("card differs from closure response")
	}
	conflict := requestJSON(t, mux, "POST", path+"/close", body, 409)
	if conflict["code"] != "invalid_status" {
		t.Fatal(conflict)
	}
	if !reflect.DeepEqual(closed, requestJSON(t, mux, "GET", path, "", 200)) {
		t.Fatal("repeat changed clinical data")
	}
	requestJSON(t, mux, "GET", "/appointments/9999", "", 404)
	requestJSON(t, mux, "POST", "/appointments/9999/close", body, 404)
	page := requestJSON(t, mux, "GET", "/appointments?patientId=1&status=completed&limit=1&sort=-scheduledAt", "", 200)
	if page["total"] != float64(2) || len(page["items"].([]any)) != 1 {
		t.Fatal(page)
	}
	requestJSON(t, mux, "GET", "/appointments?from=2030-01-01T00:00:00Z", "", 422)
	requestJSON(t, mux, "DELETE", "/diagnoses/1", "", 409)
}
