package testsupport

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

func OpenDatabase(t *testing.T, migrations ...string) *sql.DB {
	t.Helper()
	if os.Getenv("MEDICA_TEST_POSTGRES") != "1" {
		t.Skip("set MEDICA_TEST_POSTGRES=1 and PG*")
	}
	admin, err := sql.Open("postgres", "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Close() })
	schema := fmt.Sprintf("directory_%d", time.Now().UnixNano())
	if _, err := admin.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Error(err)
		}
	})
	database, err := sql.Open("postgres", "search_path="+schema)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	for _, filename := range migrations {
		script, err := os.ReadFile("../../../db/migrations/" + filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := database.Exec(string(script)); err != nil {
			t.Fatal(err)
		}
	}
	return database
}

func RequestJSON(t *testing.T, handler http.Handler, method, path, body string, status int) map[string]any {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != status {
		t.Fatalf("%s %s: got %d %s, want %d", method, path, response.Code, response.Body, status)
	}
	if status == 204 {
		if response.Body.Len() != 0 {
			t.Fatal("204 must have no body")
		}
		return nil
	}
	var result map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func ClinicalDatabase(t *testing.T) *sql.DB {
	t.Helper()
	database := OpenDatabase(t, "000001_init_schema.up.sql", "000002_prevent_appointment_overlap.up.sql")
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
		content, err := os.ReadFile("../../../db/migrations/" + filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := database.Exec(string(content)); err != nil {
			t.Fatal(err)
		}
	}
	return database
}
