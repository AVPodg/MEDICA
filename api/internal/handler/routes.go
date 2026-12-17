package handler

import (
	"context"
	"net/http"

	"github.com/AVPodg/MEDICA/api/internal/service"
)

func NewHandler(ping func(context.Context) error, directory *service.Directory, booking *service.Booking, clinical *service.Clinical, reports *service.Reports, self service.Self) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health(ping))
	RegisterDirectory(mux, directory)
	registerSelf(mux, self)
	RegisterAppointments(mux, booking)
	RegisterClinical(mux, clinical)
	RegisterReports(mux, reports)
	return ProtectWrites(mux)
}

type directoryHandler struct{ service *service.Directory }

func RegisterDirectory(mux *http.ServeMux, directory *service.Directory) {
	handler := &directoryHandler{service: directory}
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

func RegisterAppointments(mux *http.ServeMux, booking *service.Booking) {
	handler := &bookingHandler{service: booking}
	mux.HandleFunc("POST /appointments", WithRequest(handler.book))
	mux.HandleFunc("POST /appointments/register-and-book", WithRequest(handler.registerAndBook))
	mux.HandleFunc("POST /appointments/{id}/reschedule", WithRequest(handler.reschedule))
	mux.HandleFunc("POST /appointments/{id}/cancel", WithRequest(handler.cancel))
}

func RegisterClinical(mux *http.ServeMux, clinical *service.Clinical) {
	handler := &clinicalHandler{service: clinical}
	mux.HandleFunc("GET /appointments", WithRequest(handler.listAppointments))
	mux.HandleFunc("GET /appointments/{id}", WithRequest(handler.getAppointment))
	mux.HandleFunc("POST /appointments/{id}/close", WithRequest(handler.closeVisit))
}

func RegisterReports(mux *http.ServeMux, source *service.Reports) {
	mux.HandleFunc("GET /reports/{name}", WithRequest(reportHandler(source)))
}
