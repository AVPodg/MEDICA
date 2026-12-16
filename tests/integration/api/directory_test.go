package api

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestDirectoryContract(t *testing.T) {
	for _, fixture := range []struct{ path, create, patch string }{
		{"patients", `{"recordNumber":"P1","fullName":"Patient","birthDate":"2000-01-01"}`, `{"phone":"123"}`},
		{"specialties", `{"name":"Therapy"}`, `{"name":"Therapy updated"}`},
		{"doctors", `{"fullName":"Doctor","licenseNumber":"D1","specialtyId":1}`, `{"active":false}`},
		{"diagnoses", `{"code":"D1","name":"Diagnosis"}`, `{"name":"Updated"}`},
	} {
		path := "/" + fixture.path
		created := requestJSON(t, "POST", path, fixture.create, 201)
		item := fmt.Sprintf("%s/%.0f", path, created["id"])
		requestJSON(t, "GET", item, "", 200)
		updated := requestJSON(t, "PATCH", item, fixture.patch, 200)
		if updated["id"] != created["id"] {
			t.Fatal("PATCH changed ID")
		}
		var changes map[string]any
		if err := json.Unmarshal([]byte(fixture.patch), &changes); err != nil {
			t.Fatal(err)
		}
		stored := requestJSON(t, "GET", item, "", 200)
		for field, value := range changes {
			if updated[field] != value || stored[field] != value {
				t.Fatalf("PATCH did not preserve %s", field)
			}
		}
	}
	conflict := requestJSON(t, "POST", "/patients", `{"recordNumber":"P1","fullName":"Duplicate","birthDate":"2000-01-01"}`, 409)
	if conflict["code"] != "duplicate_record" {
		t.Fatal(conflict)
	}
	linked := requestJSON(t, "DELETE", "/specialties/1", "", 409)
	if linked["code"] != "linked_record" {
		t.Fatal(linked)
	}
	requestJSON(t, "PATCH", "/doctors/1", `{"active":true}`, 200)
	doctors := requestJSON(t, "GET", "/doctors?specialtyId=1&active=true", "", 200)
	if doctors["total"] != float64(1) {
		t.Fatal(doctors)
	}
	requestJSON(t, "GET", "/doctors?specialtyId=999", "", 404)
	patient := requestJSON(t, "GET", "/patients?recordNumber=P1", "", 200)
	if patient["total"] != float64(1) {
		t.Fatal(patient)
	}
	emptyCard := requestJSON(t, "GET", "/patients?recordNumber=", "", 200)
	if emptyCard["total"] != float64(0) {
		t.Fatal(emptyCard)
	}
	literalSearch := requestJSON(t, "GET", "/patients?search=%25", "", 200)
	if literalSearch["total"] != float64(0) {
		t.Fatal(literalSearch)
	}
	requestJSON(t, "POST", "/patients", `{"recordNumber":"P2","fullName":"Patient","birthDate":"2000-01-01"}`, 201)
	first := requestJSON(t, "GET", "/patients?sort=fullName&limit=1&offset=0", "", 200)
	second := requestJSON(t, "GET", "/patients?sort=fullName&limit=1&offset=1", "", 200)
	firstID := first["items"].([]any)[0].(map[string]any)["id"]
	secondID := second["items"].([]any)[0].(map[string]any)["id"]
	if firstID == secondID || first["total"] != float64(2) {
		t.Fatal(first, second)
	}
	empty := requestJSON(t, "GET", "/patients?offset=100", "", 200)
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
		requestJSON(t, invalid.method, invalid.path, invalid.body, 422)
	}
	for _, path := range []string{"patients/1", fmt.Sprintf("patients/%.0f", secondID), "doctors/1", "specialties/1", "diagnoses/1"} {
		requestJSON(t, "DELETE", "/"+path, "", 204)
		requestJSON(t, "GET", "/"+path, "", 404)
	}
}
