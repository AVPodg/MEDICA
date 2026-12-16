package repository

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/AVPodg/MEDICA/api/internal/handler"
	"github.com/AVPodg/MEDICA/api/internal/service"
	"github.com/AVPodg/MEDICA/api/internal/testsupport"
)

type clinicStore interface {
	service.DirectoryRepository
	service.BookingRepository
}

func TestBookingContract(t *testing.T) {
	t.Run("memory", func(t *testing.T) { checkBookingContract(t, NewMemoryStore()) })
	t.Run("postgres", func(t *testing.T) {
		database := testsupport.OpenDatabase(t,
			"000001_init_schema.up.sql",
			"000002_prevent_appointment_overlap.up.sql",
			"000003_book_appointment.up.sql",
			"000004_register_and_book.up.sql",
			"000005_manage_appointment.up.sql",
			"000006_appointment_status.up.sql",
		)
		checkBookingContract(t, NewPostgresStore(database))
	})
}

func checkBookingContract(t *testing.T, store clinicStore) {
	t.Helper()
	mux := http.NewServeMux()
	handler.RegisterDirectory(mux, service.NewDirectory(store))
	handler.RegisterAppointments(mux, service.NewBooking(store))
	testsupport.RequestJSON(t, mux, "POST", "/specialties", `{"name":"Therapy"}`, 201)
	for id := 1; id <= 2; id++ {
		patient := fmt.Sprintf(`{"recordNumber":"P%d","fullName":"Patient","birthDate":"2000-01-01"}`, id)
		testsupport.RequestJSON(t, mux, "POST", "/patients", patient, 201)
		doctor := fmt.Sprintf(`{"fullName":"Doctor","licenseNumber":"D%d","specialtyId":1}`, id)
		testsupport.RequestJSON(t, mux, "POST", "/doctors", doctor, 201)
	}
	testsupport.RequestJSON(t, mux, "POST", "/doctors", `{"fullName":"Inactive","licenseNumber":"D3","specialtyId":1,"active":false}`, 201)
	booking := `{"patientId":1,"doctorId":1,"scheduledAt":"2030-01-15T10:00:00+03:00","duration":30}`
	first := testsupport.RequestJSON(t, mux, "POST", "/appointments", booking, 201)
	firstID := int64(first["id"].(float64))
	for _, conflict := range []struct{ body, code string }{
		{`{"patientId":2,"doctorId":1,"scheduledAt":"2030-01-15T10:10:00+03:00","duration":30}`, "doctor_busy"},
		{`{"patientId":1,"doctorId":2,"scheduledAt":"2030-01-15T10:10:00+03:00","duration":30}`, "patient_busy"},
		{booking, "doctor_busy"},
		{`{"patientId":1,"doctorId":3,"scheduledAt":"2030-01-15T10:00:00+03:00","duration":30}`, "inactive_doctor"},
	} {
		response := testsupport.RequestJSON(t, mux, "POST", "/appointments", conflict.body, 409)
		if response["code"] != conflict.code {
			t.Fatal(response)
		}
	}
	for _, body := range []string{
		`{"patientId":999,"doctorId":1,"scheduledAt":"2030-01-15T11:00:00Z","duration":30}`,
		`{"patientId":1,"doctorId":999,"scheduledAt":"2030-01-15T11:00:00Z","duration":30}`,
	} {
		testsupport.RequestJSON(t, mux, "POST", "/appointments", body, 404)
	}
	for _, body := range []string{
		`{"patientId":1,"doctorId":1,"scheduledAt":"2030-01-15T11:00:00","duration":30}`,
		`{"patientId":1,"doctorId":1,"scheduledAt":"2030-01-15T11:00:00Z","duration":9}`,
		`{"patientId":1,"doctorId":1,"scheduledAt":"2030-01-15T11:00:00Z","duration":241}`,
		`{"patientId":1,"doctorId":1,"scheduledAt":"2030-01-15T11:00:00Z"}`,
	} {
		testsupport.RequestJSON(t, mux, "POST", "/appointments", body, 422)
	}
	failedRegistration := `{"patient":{"recordNumber":"ROLLBACK","fullName":"New","birthDate":"2000-01-01"},"doctorId":1,"scheduledAt":"2030-01-15T10:00:00+03:00","duration":30}`
	testsupport.RequestJSON(t, mux, "POST", "/appointments/register-and-book", failedRegistration, 409)
	patients := testsupport.RequestJSON(t, mux, "GET", "/patients?recordNumber=ROLLBACK", "", 200)
	if patients["total"] != float64(0) {
		t.Fatal("failed booking saved a patient", patients)
	}
	registration := `{"patient":{"recordNumber":"NEW","fullName":"New","birthDate":"2000-01-01"},"doctorId":2,"scheduledAt":"2030-01-15T11:00:00+03:00","duration":30}`
	created := testsupport.RequestJSON(t, mux, "POST", "/appointments/register-and-book", registration, 201)
	if created["patientId"].(float64) < 1 || created["id"].(float64) < 1 {
		t.Fatal(created)
	}
	testsupport.RequestJSON(t, mux, "POST", "/appointments/register-and-book", registration, 409)
	for _, body := range []string{
		`{"patient":{"recordNumber":"X","fullName":"New","birthDate":"2000-01-01","phone":null},"doctorId":1,"scheduledAt":"2030-01-15T11:00:00Z","duration":30}`,
		`{"patient":{"recordNumber":"X","fullName":"New","birthDate":"2000-01-01","unexpected":true},"doctorId":1,"scheduledAt":"2030-01-15T11:00:00Z","duration":30}`,
	} {
		testsupport.RequestJSON(t, mux, "POST", "/appointments/register-and-book", body, 422)
	}
	path := fmt.Sprintf("/appointments/%d", firstID)
	moved := testsupport.RequestJSON(t, mux, "POST", path+"/reschedule", `{"scheduledAt":"2030-01-15T12:00:00.123456+03:00","duration":30}`, 200)
	if moved["scheduledAt"] != "2030-01-15T12:00:00.123456+03:00" || moved["status"] != "scheduled" {
		t.Fatal(moved)
	}
	testsupport.RequestJSON(t, mux, "POST", "/appointments", booking, 201)
	testsupport.RequestJSON(t, mux, "POST", path+"/reschedule", `{"scheduledAt":"2030-01-15T10:10:00+03:00","duration":30}`, 409)
	testsupport.RequestJSON(t, mux, "POST", "/appointments", `{"patientId":2,"doctorId":1,"scheduledAt":"2030-01-15T12:00:00+03:00","duration":30}`, 409)
	cancelled := testsupport.RequestJSON(t, mux, "POST", path+"/cancel", "", 200)
	if cancelled["status"] != "cancelled" || cancelled["scheduledAt"] != moved["scheduledAt"] {
		t.Fatal(cancelled)
	}
	repeat := testsupport.RequestJSON(t, mux, "POST", path+"/cancel", "", 409)
	if repeat["code"] != "invalid_status" {
		t.Fatal(repeat)
	}
	testsupport.RequestJSON(t, mux, "POST", path+"/reschedule", `{"scheduledAt":"2030-01-15T15:00:00Z","duration":30}`, 409)
	testsupport.RequestJSON(t, mux, "POST", "/appointments", `{"patientId":2,"doctorId":1,"scheduledAt":"2030-01-15T12:00:00+03:00","duration":30}`, 201)
	testsupport.RequestJSON(t, mux, "POST", "/appointments", `{"patientId":1,"doctorId":1,"scheduledAt":"2030-01-15T12:30:00+03:00","duration":10}`, 201)
	testsupport.RequestJSON(t, mux, "POST", "/appointments/999999/cancel", "", 404)
	testsupport.RequestJSON(t, mux, "POST", "/appointments/999999/reschedule", `{"scheduledAt":"2030-01-15T15:00:00Z","duration":30}`, 404)
	testsupport.RequestJSON(t, mux, "DELETE", "/patients/1", "", 409)
	testsupport.RequestJSON(t, mux, "DELETE", "/doctors/1", "", 409)
}
