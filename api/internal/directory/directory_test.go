package directory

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
)

func TestDirectoryContract(t *testing.T) {
	t.Run("memory", func(t *testing.T) { checkContract(t, NewMemoryStore()) })
	t.Run("postgres", func(t *testing.T) {
		if os.Getenv("MEDICA_TEST_POSTGRES") != "1" {
			t.Skip("set MEDICA_TEST_POSTGRES=1 and PG*")
		}
		admin, err := sql.Open("postgres", "")
		if err != nil {
			t.Fatal(err)
		}
		defer admin.Close()
		schema := fmt.Sprintf("directory_%d", time.Now().UnixNano())
		if _, err := admin.Exec("CREATE SCHEMA " + schema); err != nil {
			t.Fatal(err)
		}
		defer admin.Exec("DROP SCHEMA " + schema + " CASCADE")
		database, err := sql.Open("postgres", "search_path="+schema)
		if err != nil {
			t.Fatal(err)
		}
		defer database.Close()
		migration, err := os.ReadFile("../../../migrations/000001_init_schema.up.sql")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := database.Exec(string(migration)); err != nil {
			t.Fatal(err)
		}
		checkContract(t, NewPostgresStore(database))
	})
}

func send(t *testing.T, handler http.Handler, method, path, body string, status int) Record {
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
	var result Record
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func checkContract(t *testing.T, store Store) {
	t.Helper()
	mux := http.NewServeMux()
	Register(mux, store)
	for _, fixture := range []struct{ path, create, patch string }{
		{"patients", `{"recordNumber":"P1","fullName":"Patient","birthDate":"2000-01-01"}`, `{"phone":"123"}`},
		{"specialties", `{"name":"Therapy"}`, `{"name":"Therapy updated"}`},
		{"doctors", `{"fullName":"Doctor","licenseNumber":"D1","specialtyId":1}`, `{"active":false}`},
		{"diagnoses", `{"code":"D1","name":"Diagnosis"}`, `{"name":"Updated"}`},
	} {
		path := "/" + fixture.path
		created := send(t, mux, "POST", path, fixture.create, 201)
		item := fmt.Sprintf("%s/%.0f", path, created["id"])
		send(t, mux, "GET", item, "", 200)
		updated := send(t, mux, "PATCH", item, fixture.patch, 200)
		if updated["id"] != created["id"] {
			t.Fatal("PATCH changed ID")
		}
		var changes Record
		if err := json.Unmarshal([]byte(fixture.patch), &changes); err != nil {
			t.Fatal(err)
		}
		stored := send(t, mux, "GET", item, "", 200)
		for field, value := range changes {
			if updated[field] != value || stored[field] != value {
				t.Fatalf("PATCH did not preserve %s", field)
			}
		}
	}
	conflict := send(t, mux, "POST", "/patients", `{"recordNumber":"P1","fullName":"Duplicate","birthDate":"2000-01-01"}`, 409)
	if conflict["code"] != "duplicate_record" {
		t.Fatal(conflict)
	}
	linked := send(t, mux, "DELETE", "/specialties/1", "", 409)
	if linked["code"] != "linked_record" {
		t.Fatal(linked)
	}
	send(t, mux, "PATCH", "/doctors/1", `{"active":true}`, 200)
	doctors := send(t, mux, "GET", "/doctors?specialtyId=1&active=true", "", 200)
	if doctors["total"] != float64(1) {
		t.Fatal(doctors)
	}
	send(t, mux, "GET", "/doctors?specialtyId=999", "", 404)
	patient := send(t, mux, "GET", "/patients?recordNumber=P1", "", 200)
	if patient["total"] != float64(1) {
		t.Fatal(patient)
	}
	send(t, mux, "POST", "/patients", `{"recordNumber":"P2","fullName":"Patient","birthDate":"2000-01-01"}`, 201)
	first := send(t, mux, "GET", "/patients?sort=fullName&limit=1&offset=0", "", 200)
	second := send(t, mux, "GET", "/patients?sort=fullName&limit=1&offset=1", "", 200)
	firstID := first["items"].([]any)[0].(map[string]any)["id"]
	secondID := second["items"].([]any)[0].(map[string]any)["id"]
	if firstID == secondID || first["total"] != float64(2) {
		t.Fatal(first, second)
	}
	empty := send(t, mux, "GET", "/patients?offset=100", "", 200)
	if len(empty["items"].([]any)) != 0 || empty["total"] != float64(2) {
		t.Fatal(empty)
	}
	for _, invalid := range []struct{ method, path, body string }{
		{"PATCH", "/patients/1", `{}`}, {"PATCH", "/patients/1", `{"id":2}`},
		{"PATCH", "/patients/1", `{"fullName":null}`}, {"PATCH", "/patients/1", `{"fullName":"  "}`},
		{"PATCH", "/patients/1", `{"birthDate":"2030-02-30"}`}, {"PATCH", "/patients/1", `{} {}`},
		{"GET", "/patients?sort=unknown", ""}, {"GET", "/patients?limit=101", ""},
		{"GET", "/patients?offset=-1", ""}, {"GET", "/patients?extra=1", ""},
	} {
		send(t, mux, invalid.method, invalid.path, invalid.body, 422)
	}
	for _, path := range []string{"patients/1", fmt.Sprintf("patients/%.0f", secondID), "doctors/1", "specialties/1", "diagnoses/1"} {
		send(t, mux, "DELETE", "/"+path, "", 204)
		send(t, mux, "GET", "/"+path, "", 404)
	}
}
