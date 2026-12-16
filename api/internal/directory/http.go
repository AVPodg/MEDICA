package directory

import (
	"net/http"

	"github.com/AVPodg/MEDICA/api/internal/httpapi"
)

type Handler struct{ store Store }

func Register(mux *http.ServeMux, store Store) {
	handler := &Handler{store: store}
	mux.HandleFunc("GET /patients", httpapi.WithRequest(handler.listPatients))
	mux.HandleFunc("POST /patients", httpapi.WithRequest(handler.createPatient))
	mux.HandleFunc("GET /patients/{id}", httpapi.WithRequest(handler.getPatient))
	mux.HandleFunc("PATCH /patients/{id}", httpapi.WithRequest(handler.updatePatient))
	mux.HandleFunc("DELETE /patients/{id}", httpapi.WithRequest(handler.deletePatient))
	mux.HandleFunc("GET /doctors", httpapi.WithRequest(handler.listDoctors))
	mux.HandleFunc("POST /doctors", httpapi.WithRequest(handler.createDoctor))
	mux.HandleFunc("GET /doctors/{id}", httpapi.WithRequest(handler.getDoctor))
	mux.HandleFunc("PATCH /doctors/{id}", httpapi.WithRequest(handler.updateDoctor))
	mux.HandleFunc("DELETE /doctors/{id}", httpapi.WithRequest(handler.deleteDoctor))
	mux.HandleFunc("GET /specialties", httpapi.WithRequest(handler.listSpecialties))
	mux.HandleFunc("POST /specialties", httpapi.WithRequest(handler.createSpecialty))
	mux.HandleFunc("GET /specialties/{id}", httpapi.WithRequest(handler.getSpecialty))
	mux.HandleFunc("PATCH /specialties/{id}", httpapi.WithRequest(handler.updateSpecialty))
	mux.HandleFunc("DELETE /specialties/{id}", httpapi.WithRequest(handler.deleteSpecialty))
	mux.HandleFunc("GET /diagnoses", httpapi.WithRequest(handler.listDiagnoses))
	mux.HandleFunc("POST /diagnoses", httpapi.WithRequest(handler.createDiagnosis))
	mux.HandleFunc("GET /diagnoses/{id}", httpapi.WithRequest(handler.getDiagnosis))
	mux.HandleFunc("PATCH /diagnoses/{id}", httpapi.WithRequest(handler.updateDiagnosis))
	mux.HandleFunc("DELETE /diagnoses/{id}", httpapi.WithRequest(handler.deleteDiagnosis))
}
