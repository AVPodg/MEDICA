package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestBookingContract(t *testing.T) {
	requestJSON(t, "POST", "/specialties", `{"name":"Therapy"}`, 201)
	for id := 1; id <= 2; id++ {
		patient := fmt.Sprintf(`{"recordNumber":"P%d","fullName":"Patient","birthDate":"2000-01-01"}`, id)
		requestJSON(t, "POST", "/patients", patient, 201)
		doctor := fmt.Sprintf(`{"fullName":"Doctor","licenseNumber":"D%d","specialtyId":1}`, id)
		requestJSON(t, "POST", "/doctors", doctor, 201)
	}
	requestJSON(t, "POST", "/doctors", `{"fullName":"Inactive","licenseNumber":"D3","specialtyId":1,"active":false}`, 201)
	booking := `{"patientId":1,"doctorId":1,"scheduledAt":"2030-01-15T10:00:00+03:00","duration":30}`
	first := requestJSON(t, "POST", "/appointments", booking, 201)
	firstID := int64(first["id"].(float64))
	for _, conflict := range []struct{ body, code string }{
		{`{"patientId":2,"doctorId":1,"scheduledAt":"2030-01-15T10:10:00+03:00","duration":30}`, "doctor_busy"},
		{`{"patientId":1,"doctorId":2,"scheduledAt":"2030-01-15T10:10:00+03:00","duration":30}`, "patient_busy"},
		{booking, "doctor_busy"},
		{`{"patientId":1,"doctorId":3,"scheduledAt":"2030-01-15T10:00:00+03:00","duration":30}`, "inactive_doctor"},
	} {
		response := requestJSON(t, "POST", "/appointments", conflict.body, 409)
		if response["code"] != conflict.code {
			t.Fatal(response)
		}
	}
	for _, body := range []string{
		`{"patientId":999,"doctorId":1,"scheduledAt":"2030-01-15T11:00:00Z","duration":30}`,
		`{"patientId":1,"doctorId":999,"scheduledAt":"2030-01-15T11:00:00Z","duration":30}`,
	} {
		requestJSON(t, "POST", "/appointments", body, 404)
	}
	for _, body := range []string{
		`{"patientId":1,"doctorId":1,"scheduledAt":"2030-01-15T11:00:00","duration":30}`,
		`{"patientId":1,"doctorId":1,"scheduledAt":"2030-01-15T11:00:00Z","duration":9}`,
		`{"patientId":1,"doctorId":1,"scheduledAt":"2030-01-15T11:00:00Z","duration":241}`,
		`{"patientId":1,"doctorId":1,"scheduledAt":"2030-01-15T11:00:00Z"}`,
	} {
		requestJSON(t, "POST", "/appointments", body, 422)
	}
	failedRegistration := `{"patient":{"recordNumber":"ROLLBACK","fullName":"New","birthDate":"2000-01-01"},"doctorId":1,"scheduledAt":"2030-01-15T10:00:00+03:00","duration":30}`
	requestJSON(t, "POST", "/appointments/register-and-book", failedRegistration, 409)
	patients := requestJSON(t, "GET", "/patients?recordNumber=ROLLBACK", "", 200)
	if patients["total"] != float64(0) {
		t.Fatal("failed booking saved a patient", patients)
	}
	registration := `{"patient":{"recordNumber":"NEW","fullName":"New","birthDate":"2000-01-01"},"doctorId":2,"scheduledAt":"2030-01-15T11:00:00+03:00","duration":30}`
	created := requestJSON(t, "POST", "/appointments/register-and-book", registration, 201)
	if created["patientId"].(float64) < 1 || created["id"].(float64) < 1 {
		t.Fatal(created)
	}
	requestJSON(t, "POST", "/appointments/register-and-book", registration, 409)
	for _, body := range []string{
		`{"patient":{"recordNumber":"X","fullName":"New","birthDate":"2000-01-01","phone":null},"doctorId":1,"scheduledAt":"2030-01-15T11:00:00Z","duration":30}`,
		`{"patient":{"recordNumber":"X","fullName":"New","birthDate":"2000-01-01","unexpected":true},"doctorId":1,"scheduledAt":"2030-01-15T11:00:00Z","duration":30}`,
	} {
		requestJSON(t, "POST", "/appointments/register-and-book", body, 422)
	}
	path := fmt.Sprintf("/appointments/%d", firstID)
	moved := requestJSON(t, "POST", path+"/reschedule", `{"scheduledAt":"2030-01-15T12:00:00.123456+03:00","duration":30}`, 200)
	if moved["scheduledAt"] != "2030-01-15T12:00:00.123456+03:00" || moved["status"] != "scheduled" {
		t.Fatal(moved)
	}
	requestJSON(t, "POST", "/appointments", booking, 201)
	requestJSON(t, "POST", path+"/reschedule", `{"scheduledAt":"2030-01-15T10:10:00+03:00","duration":30}`, 409)
	requestJSON(t, "POST", "/appointments", `{"patientId":2,"doctorId":1,"scheduledAt":"2030-01-15T12:00:00+03:00","duration":30}`, 409)
	cancelled := requestJSON(t, "POST", path+"/cancel", "", 200)
	if cancelled["status"] != "cancelled" || cancelled["scheduledAt"] != moved["scheduledAt"] {
		t.Fatal(cancelled)
	}
	repeat := requestJSON(t, "POST", path+"/cancel", "", 409)
	if repeat["code"] != "invalid_status" {
		t.Fatal(repeat)
	}
	requestJSON(t, "POST", path+"/reschedule", `{"scheduledAt":"2030-01-15T15:00:00Z","duration":30}`, 409)
	requestJSON(t, "POST", "/appointments", `{"patientId":2,"doctorId":1,"scheduledAt":"2030-01-15T12:00:00+03:00","duration":30}`, 201)
	requestJSON(t, "POST", "/appointments", `{"patientId":1,"doctorId":1,"scheduledAt":"2030-01-15T12:30:00+03:00","duration":10}`, 201)
	requestJSON(t, "POST", "/appointments/999999/cancel", "", 404)
	requestJSON(t, "POST", "/appointments/999999/reschedule", `{"scheduledAt":"2030-01-15T15:00:00Z","duration":30}`, 404)
	requestJSON(t, "DELETE", "/patients/1", "", 409)
	requestJSON(t, "DELETE", "/doctors/1", "", 409)
	requestJSON(t, "GET", "/appointments?from=0001-01-01T00:00:00Z&to=2030-01-01T00:00:00Z", "", 200)
	if requestJSON(t, "GET", path, "", 200)["status"] != "cancelled" {
		t.Fatal("cancellation lost")
	}
	t.Run("one slot", checkConcurrentBooking)
}

func checkConcurrentBooking(t *testing.T) {
	const body = `{"patientId":1,"doctorId":1,"scheduledAt":"2040-01-15T10:00:00Z","duration":30}`
	const workers = 8
	start := make(chan struct{})
	outcomes := make(chan int, workers)
	for range workers {
		go func() {
			<-start
			res, err := client.Post(strings.TrimRight(os.Getenv("MEDICA_TEST_API_URL"), "/")+"/appointments", "application/json", strings.NewReader(body))
			if err != nil {
				t.Error(err)
				outcomes <- 0
				return
			}
			defer res.Body.Close()
			var reply struct {
				ID   int64
				Code string
			}
			if err := json.NewDecoder(res.Body).Decode(&reply); err != nil {
				t.Error(err)
			}
			if res.StatusCode == 409 && reply.Code != "doctor_busy" && reply.Code != "patient_busy" {
				t.Error(reply)
			}
			if res.StatusCode == 201 && reply.ID <= 0 {
				t.Error(reply)
			}
			outcomes <- res.StatusCode
		}()
	}
	close(start)
	counts := map[int]int{}
	for range workers {
		counts[<-outcomes]++
	}
	if counts[http.StatusCreated] != 1 || counts[http.StatusConflict] != workers-1 {
		t.Fatal(counts)
	}
	page := requestJSON(t, "GET", "/appointments?doctorId=1&from=2040-01-15T10:00:00Z&to=2040-01-15T10:30:00Z", "", 200)
	if page["total"] != float64(1) {
		t.Fatal(page)
	}
}
