package httpapi

import (
	"context"
	"net/http"

	"github.com/AVPodg/MEDICA/api/internal/appointments"
	"github.com/AVPodg/MEDICA/api/internal/directory"
	"github.com/AVPodg/MEDICA/api/internal/reports"
)

type ClinicStore interface {
	directory.Store
	appointments.BookingStore
	appointments.ClinicalStore
}

func NewHandler(ping func(context.Context) error, store ClinicStore, source reports.ReportSource) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health(ping))
	RegisterDirectory(mux, store)
	RegisterAppointments(mux, store)
	RegisterClinical(mux, store)
	RegisterReports(mux, source)
	return ProtectWrites(mux)
}

type directoryHandler struct{ store directory.Store }

func RegisterDirectory(mux *http.ServeMux, store directory.Store) {
	handler := &directoryHandler{store: store}
	mux.HandleFunc("GET /patients", WithRequest(handler.listPatients))
	mux.HandleFunc("POST /patients", WithRequest(handler.createPatient))
	mux.HandleFunc("GET /patients/{id}", WithRequest(handler.getPatient))
	mux.HandleFunc("PATCH /patients/{id}", WithRequest(handler.updatePatient))
	mux.HandleFunc("DELETE /patients/{id}", WithRequest(handler.deletePatient))
	mux.HandleFunc("GET /doctors", WithRequest(handler.listDoctors))
	mux.HandleFunc("POST /doctors", WithRequest(handler.createDoctor))
	mux.HandleFunc("GET /doctors/{id}", WithRequest(handler.getDoctor))
	mux.HandleFunc("PATCH /doctors/{id}", WithRequest(handler.updateDoctor))
	mux.HandleFunc("DELETE /doctors/{id}", WithRequest(handler.deleteDoctor))
	mux.HandleFunc("GET /specialties", WithRequest(handler.listSpecialties))
	mux.HandleFunc("POST /specialties", WithRequest(handler.createSpecialty))
	mux.HandleFunc("GET /specialties/{id}", WithRequest(handler.getSpecialty))
	mux.HandleFunc("PATCH /specialties/{id}", WithRequest(handler.updateSpecialty))
	mux.HandleFunc("DELETE /specialties/{id}", WithRequest(handler.deleteSpecialty))
	mux.HandleFunc("GET /diagnoses", WithRequest(handler.listDiagnoses))
	mux.HandleFunc("POST /diagnoses", WithRequest(handler.createDiagnosis))
	mux.HandleFunc("GET /diagnoses/{id}", WithRequest(handler.getDiagnosis))
	mux.HandleFunc("PATCH /diagnoses/{id}", WithRequest(handler.updateDiagnosis))
	mux.HandleFunc("DELETE /diagnoses/{id}", WithRequest(handler.deleteDiagnosis))
}

func RegisterAppointments(mux *http.ServeMux, store appointments.BookingStore) {
	handler := &bookingHandler{store: store}
	mux.HandleFunc("POST /appointments", WithRequest(handler.book))
	mux.HandleFunc("POST /appointments/register-and-book", WithRequest(handler.registerAndBook))
	mux.HandleFunc("POST /appointments/{id}/reschedule", WithRequest(handler.reschedule))
	mux.HandleFunc("POST /appointments/{id}/cancel", WithRequest(handler.cancel))
}

func RegisterClinical(mux *http.ServeMux, store appointments.ClinicalStore) {
	handler := &clinicalHandler{store: store}
	mux.HandleFunc("GET /appointments", WithRequest(handler.listAppointments))
	mux.HandleFunc("GET /appointments/{id}", WithRequest(handler.getAppointment))
	mux.HandleFunc("POST /appointments/{id}/close", WithRequest(handler.closeVisit))
}

func RegisterReports(mux *http.ServeMux, source reports.ReportSource) {
	mux.HandleFunc("GET /reports/{name}", WithRequest(reportHandler(source)))
}
