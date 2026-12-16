package api

import (
	"fmt"
	"reflect"
	"testing"
)

func TestClinicalContract(t *testing.T) {
	legacy := requestJSON(t, "GET", "/appointments/1", "", 200)
	if legacy["status"] != "completed" || legacy["result"] != nil {
		t.Fatal(legacy)
	}
	created := requestJSON(t, "POST", "/appointments", `{"patientId":1,"doctorId":1,"scheduledAt":"2031-01-01T10:00:00Z","duration":30}`, 201)
	path := fmt.Sprintf("/appointments/%.0f", created["id"])
	for _, body := range []string{
		`{"conclusion":" ","diagnoses":[],"prescriptions":[]}`,
		`{"conclusion":"Done","diagnoses":[{"diagnosisId":1}],"prescriptions":[]}`,
		`{"conclusion":"Done","diagnoses":[{"diagnosisId":1,"primary":true},{"diagnosisId":1,"primary":false}],"prescriptions":[]}`,
		`{"conclusion":"Done","diagnoses":[],"prescriptions":[{"medication":"M","dose":0,"unit":"mg","timesPerDay":1,"days":1}]}`,
	} {
		requestJSON(t, "POST", path+"/close", body, 422)
	}
	requestJSON(t, "POST", path+"/close", `{"conclusion":"Rollback","diagnoses":[{"diagnosisId":999,"primary":true}],"prescriptions":[]}`, 404)
	before := requestJSON(t, "GET", path, "", 200)
	if before["status"] != "scheduled" || before["result"] != nil {
		t.Fatal(before)
	}
	body := `{"conclusion":"Done","diagnoses":[{"diagnosisId":1,"primary":true,"note":"Primary"}],"prescriptions":[{"medication":"M","dose":0.29,"unit":"mg","timesPerDay":2,"days":5,"instructions":"After meal"}]}`
	closed := requestJSON(t, "POST", path+"/close", body, 200)
	result := closed["result"].(map[string]any)
	if closed["status"] != "completed" || result["conclusion"] != "Done" || len(result["diagnoses"].([]any)) != 1 || len(result["prescriptions"].([]any)) != 1 {
		t.Fatal(closed)
	}
	if !reflect.DeepEqual(closed, requestJSON(t, "GET", path, "", 200)) {
		t.Fatal("card differs from closure response")
	}
	conflict := requestJSON(t, "POST", path+"/close", body, 409)
	if conflict["code"] != "invalid_status" {
		t.Fatal(conflict)
	}
	if !reflect.DeepEqual(closed, requestJSON(t, "GET", path, "", 200)) {
		t.Fatal("repeat changed clinical data")
	}
	requestJSON(t, "GET", "/appointments/9999", "", 404)
	requestJSON(t, "POST", "/appointments/9999/close", body, 404)
	page := requestJSON(t, "GET", "/appointments?patientId=1&status=completed&limit=1&sort=-scheduledAt", "", 200)
	if page["total"] != float64(2) || len(page["items"].([]any)) != 1 {
		t.Fatal(page)
	}
	requestJSON(t, "GET", "/appointments?from=2030-01-01T00:00:00Z", "", 422)
	requestJSON(t, "DELETE", "/diagnoses/1", "", 409)

	created = requestJSON(t, "POST", "/appointments", `{"patientId":1,"doctorId":1,"scheduledAt":"2032-01-01T10:00:00Z","duration":30}`, 201)
	path = fmt.Sprintf("/appointments/%.0f", created["id"])
	body = `{"conclusion":"Rollback","diagnoses":[{"diagnosisId":1,"primary":true}],"prescriptions":[{"medication":"OK","dose":1,"unit":"mg","timesPerDay":1,"days":1},{"medication":"FAIL","dose":1,"unit":"mg","timesPerDay":1,"days":1}]}`
	requestJSON(t, "POST", path+"/close", body, 422)
	appointment := requestJSON(t, "GET", path, "", 200)
	if appointment["status"] != "scheduled" || appointment["result"] != nil {
		t.Fatal("partial closure survived", appointment)
	}
}
