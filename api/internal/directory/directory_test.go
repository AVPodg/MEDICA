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

type jsonResponse map[string]any

func TestDirectoryContract(t *testing.T) {
	t.Run("memory", func(t *testing.T) { checkDirectoryContract(t, NewMemoryStore()) })
	t.Run("postgres", func(t *testing.T) {
		database := directoryTestDatabase(t, "000001_init_schema.up.sql")
		checkDirectoryContract(t, NewPostgresStore(database))
	})
}

func directoryTestDatabase(t *testing.T, migrations ...string) *sql.DB {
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
		script, err := os.ReadFile("../../../migrations/" + filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := database.Exec(string(script)); err != nil {
			t.Fatal(err)
		}
	}
	return database
}

func requestJSON(t *testing.T, handler http.Handler, method, path, body string, status int) jsonResponse {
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
	var result jsonResponse
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func checkDirectoryContract(t *testing.T, store Store) {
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
		created := requestJSON(t, mux, "POST", path, fixture.create, 201)
		item := fmt.Sprintf("%s/%.0f", path, created["id"])
		requestJSON(t, mux, "GET", item, "", 200)
		updated := requestJSON(t, mux, "PATCH", item, fixture.patch, 200)
		if updated["id"] != created["id"] {
			t.Fatal("PATCH changed ID")
		}
		var changes jsonResponse
		if err := json.Unmarshal([]byte(fixture.patch), &changes); err != nil {
			t.Fatal(err)
		}
		stored := requestJSON(t, mux, "GET", item, "", 200)
		for field, value := range changes {
			if updated[field] != value || stored[field] != value {
				t.Fatalf("PATCH did not preserve %s", field)
			}
		}
	}
	conflict := requestJSON(t, mux, "POST", "/patients", `{"recordNumber":"P1","fullName":"Duplicate","birthDate":"2000-01-01"}`, 409)
	if conflict["code"] != "duplicate_record" {
		t.Fatal(conflict)
	}
	linked := requestJSON(t, mux, "DELETE", "/specialties/1", "", 409)
	if linked["code"] != "linked_record" {
		t.Fatal(linked)
	}
	requestJSON(t, mux, "PATCH", "/doctors/1", `{"active":true}`, 200)
	doctors := requestJSON(t, mux, "GET", "/doctors?specialtyId=1&active=true", "", 200)
	if doctors["total"] != float64(1) {
		t.Fatal(doctors)
	}
	requestJSON(t, mux, "GET", "/doctors?specialtyId=999", "", 404)
	patient := requestJSON(t, mux, "GET", "/patients?recordNumber=P1", "", 200)
	if patient["total"] != float64(1) {
		t.Fatal(patient)
	}
	emptyCard := requestJSON(t, mux, "GET", "/patients?recordNumber=", "", 200)
	if emptyCard["total"] != float64(0) {
		t.Fatal(emptyCard)
	}
	literalSearch := requestJSON(t, mux, "GET", "/patients?search=%25", "", 200)
	if literalSearch["total"] != float64(0) {
		t.Fatal(literalSearch)
	}
	requestJSON(t, mux, "POST", "/patients", `{"recordNumber":"P2","fullName":"Patient","birthDate":"2000-01-01"}`, 201)
	first := requestJSON(t, mux, "GET", "/patients?sort=fullName&limit=1&offset=0", "", 200)
	second := requestJSON(t, mux, "GET", "/patients?sort=fullName&limit=1&offset=1", "", 200)
	firstID := first["items"].([]any)[0].(map[string]any)["id"]
	secondID := second["items"].([]any)[0].(map[string]any)["id"]
	if firstID == secondID || first["total"] != float64(2) {
		t.Fatal(first, second)
	}
	empty := requestJSON(t, mux, "GET", "/patients?offset=100", "", 200)
	if len(empty["items"].([]any)) != 0 || empty["total"] != float64(2) {
		t.Fatal(empty)
	}
	for _, invalid := range []struct{ method, path, body string }{
		{"PATCH", "/patients/1", `{}`}, {"PATCH", "/patients/1", `{"id":2}`},
		{"PATCH", "/patients/1", `{"fullName":null}`}, {"PATCH", "/patients/1", `{"fullName":"  "}`},
		{"PATCH", "/patients/1", `{"birthDate":"2030-02-30"}`}, {"PATCH", "/patients/1", `{} {}`},
		{"GET", "/patients?=unknown", ""},
		{"PATCH", "/patients/1", `{"":"extra","fullName":"Changed"}`},
		{"GET", "/patients?sort=unknown", ""}, {"GET", "/patients?limit=101", ""},
		{"GET", "/patients?offset=-1", ""}, {"GET", "/patients?extra=1", ""},
	} {
		requestJSON(t, mux, invalid.method, invalid.path, invalid.body, 422)
	}
	for _, path := range []string{"patients/1", fmt.Sprintf("patients/%.0f", secondID), "doctors/1", "specialties/1", "diagnoses/1"} {
		requestJSON(t, mux, "DELETE", "/"+path, "", 204)
		requestJSON(t, mux, "GET", "/"+path, "", 404)
	}
}
