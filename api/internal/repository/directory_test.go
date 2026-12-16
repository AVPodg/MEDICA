package repository

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/AVPodg/MEDICA/api/internal/handler"
	"github.com/AVPodg/MEDICA/api/internal/service"
	"github.com/AVPodg/MEDICA/api/internal/testsupport"
)

func TestDirectoryContract(t *testing.T) {
	t.Run("memory", func(t *testing.T) { checkDirectoryContract(t, NewMemoryStore()) })
	t.Run("postgres", func(t *testing.T) {
		database := testsupport.OpenDatabase(t, "000001_init_schema.up.sql")
		checkDirectoryContract(t, NewPostgresStore(database))
	})
}

func checkDirectoryContract(t *testing.T, store service.DirectoryRepository) {
	t.Helper()
	mux := http.NewServeMux()
	handler.RegisterDirectory(mux, service.NewDirectory(store))
	for _, fixture := range []struct{ path, create, patch string }{
		{"patients", `{"recordNumber":"P1","fullName":"Patient","birthDate":"2000-01-01"}`, `{"phone":"123"}`},
		{"specialties", `{"name":"Therapy"}`, `{"name":"Therapy updated"}`},
		{"doctors", `{"fullName":"Doctor","licenseNumber":"D1","specialtyId":1}`, `{"active":false}`},
		{"diagnoses", `{"code":"D1","name":"Diagnosis"}`, `{"name":"Updated"}`},
	} {
		path := "/" + fixture.path
		created := testsupport.RequestJSON(t, mux, "POST", path, fixture.create, 201)
		item := fmt.Sprintf("%s/%.0f", path, created["id"])
		testsupport.RequestJSON(t, mux, "GET", item, "", 200)
		updated := testsupport.RequestJSON(t, mux, "PATCH", item, fixture.patch, 200)
		if updated["id"] != created["id"] {
			t.Fatal("PATCH changed ID")
		}
		var changes map[string]any
		if err := json.Unmarshal([]byte(fixture.patch), &changes); err != nil {
			t.Fatal(err)
		}
		stored := testsupport.RequestJSON(t, mux, "GET", item, "", 200)
		for field, value := range changes {
			if updated[field] != value || stored[field] != value {
				t.Fatalf("PATCH did not preserve %s", field)
			}
		}
	}
	conflict := testsupport.RequestJSON(t, mux, "POST", "/patients", `{"recordNumber":"P1","fullName":"Duplicate","birthDate":"2000-01-01"}`, 409)
	if conflict["code"] != "duplicate_record" {
		t.Fatal(conflict)
	}
	linked := testsupport.RequestJSON(t, mux, "DELETE", "/specialties/1", "", 409)
	if linked["code"] != "linked_record" {
		t.Fatal(linked)
	}
	testsupport.RequestJSON(t, mux, "PATCH", "/doctors/1", `{"active":true}`, 200)
	doctors := testsupport.RequestJSON(t, mux, "GET", "/doctors?specialtyId=1&active=true", "", 200)
	if doctors["total"] != float64(1) {
		t.Fatal(doctors)
	}
	testsupport.RequestJSON(t, mux, "GET", "/doctors?specialtyId=999", "", 404)
	patient := testsupport.RequestJSON(t, mux, "GET", "/patients?recordNumber=P1", "", 200)
	if patient["total"] != float64(1) {
		t.Fatal(patient)
	}
	emptyCard := testsupport.RequestJSON(t, mux, "GET", "/patients?recordNumber=", "", 200)
	if emptyCard["total"] != float64(0) {
		t.Fatal(emptyCard)
	}
	literalSearch := testsupport.RequestJSON(t, mux, "GET", "/patients?search=%25", "", 200)
	if literalSearch["total"] != float64(0) {
		t.Fatal(literalSearch)
	}
	testsupport.RequestJSON(t, mux, "POST", "/patients", `{"recordNumber":"P2","fullName":"Patient","birthDate":"2000-01-01"}`, 201)
	first := testsupport.RequestJSON(t, mux, "GET", "/patients?sort=fullName&limit=1&offset=0", "", 200)
	second := testsupport.RequestJSON(t, mux, "GET", "/patients?sort=fullName&limit=1&offset=1", "", 200)
	firstID := first["items"].([]any)[0].(map[string]any)["id"]
	secondID := second["items"].([]any)[0].(map[string]any)["id"]
	if firstID == secondID || first["total"] != float64(2) {
		t.Fatal(first, second)
	}
	empty := testsupport.RequestJSON(t, mux, "GET", "/patients?offset=100", "", 200)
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
		testsupport.RequestJSON(t, mux, invalid.method, invalid.path, invalid.body, 422)
	}
	for _, path := range []string{"patients/1", fmt.Sprintf("patients/%.0f", secondID), "doctors/1", "specialties/1", "diagnoses/1"} {
		testsupport.RequestJSON(t, mux, "DELETE", "/"+path, "", 204)
		testsupport.RequestJSON(t, mux, "GET", "/"+path, "", 404)
	}
}
