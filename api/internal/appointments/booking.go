package appointments

import (
	"context"
	"io"
	"net/http"

	"github.com/AVPodg/MEDICA/api/internal/directory"
	"github.com/AVPodg/MEDICA/api/internal/httpapi"
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

type BookingStore interface {
	Book(context.Context, BookingRequest) (int64, error)
	RegisterAndBook(context.Context, RegistrationRequest) (RegisteredAppointment, error)
	Reschedule(context.Context, int64, RescheduleRequest) (Appointment, error)
	Cancel(context.Context, int64) (Appointment, error)
}

type BookingRequest struct {
	PatientID   int64  `json:"patientId"`
	DoctorID    int64  `json:"doctorId"`
	ScheduledAt string `json:"scheduledAt"`
	Duration    int    `json:"duration"`
	Complaint   string `json:"complaint"`
}

type RegistrationRequest struct {
	Patient     *directory.PatientInput `json:"patient"`
	DoctorID    int64                   `json:"doctorId"`
	ScheduledAt string                  `json:"scheduledAt"`
	Duration    int                     `json:"duration"`
	Complaint   string                  `json:"complaint"`
}

type RescheduleRequest struct {
	ScheduledAt string `json:"scheduledAt"`
	Duration    int    `json:"duration"`
}

type RegisteredAppointment struct {
	ID        int64 `json:"id"`
	PatientID int64 `json:"patientId"`
}

type Appointment struct {
	ID          int64           `json:"id"`
	PatientID   int64           `json:"patientId"`
	DoctorID    int64           `json:"doctorId"`
	ScheduledAt string          `json:"scheduledAt"`
	Duration    int             `json:"duration"`
	Status      string          `json:"status"`
	Complaint   string          `json:"complaint"`
	Result      *ClinicalResult `json:"result"`
}

type ClinicalResult struct {
	Conclusion    *string          `json:"conclusion"`
	Diagnoses     []VisitDiagnosis `json:"diagnoses"`
	Prescriptions []Prescription   `json:"prescriptions"`
}

type VisitDiagnosis struct {
	DiagnosisID int64  `json:"diagnosisId"`
	Primary     bool   `json:"primary"`
	Note        string `json:"note"`
}

type Prescription struct {
	Medication   string  `json:"medication"`
	Dose         float64 `json:"dose"`
	Unit         string  `json:"unit"`
	TimesPerDay  int     `json:"timesPerDay"`
	Days         int     `json:"days"`
	Instructions string  `json:"instructions"`
}

func validateVisitTime(scheduledAt string, duration int) string {
	if !validation.ValidTimestamp(scheduledAt) {
		return "scheduledAt"
	}
	if duration < 10 || duration > 240 {
		return "duration"
	}
	return ""
}

func (input BookingRequest) validate() string {
	if input.PatientID < 1 || input.PatientID > validation.MaximumID {
		return "patientId"
	}
	if input.DoctorID < 1 || input.DoctorID > validation.MaximumID {
		return "doctorId"
	}
	if !validation.ValidOptionalText(input.Complaint, 0) {
		return "complaint"
	}
	return validateVisitTime(input.ScheduledAt, input.Duration)
}

func (input RegistrationRequest) validate() string {
	if input.Patient == nil {
		return "patient"
	}
	if field := input.Patient.ValidateCreation(); field != "" {
		return "patient." + field
	}
	if input.DoctorID < 1 || input.DoctorID > validation.MaximumID {
		return "doctorId"
	}
	if !validation.ValidOptionalText(input.Complaint, 0) {
		return "complaint"
	}
	return validateVisitTime(input.ScheduledAt, input.Duration)
}

type BookingHandler struct{ store BookingStore }

func RegisterAppointments(mux *http.ServeMux, store BookingStore) {
	handler := &BookingHandler{store: store}
	mux.HandleFunc("POST /appointments", httpapi.WithRequest(handler.book))
	mux.HandleFunc("POST /appointments/register-and-book", httpapi.WithRequest(handler.registerAndBook))
	mux.HandleFunc("POST /appointments/{id}/reschedule", httpapi.WithRequest(handler.reschedule))
	mux.HandleFunc("POST /appointments/{id}/cancel", httpapi.WithRequest(handler.cancel))
}

func (handler *BookingHandler) book(response http.ResponseWriter, request *http.Request) {
	var input BookingRequest
	fields := []string{"patientId", "doctorId", "scheduledAt", "duration", "complaint"}
	if !httpapi.ReadJSON(response, request, &input, fields) {
		return
	}
	if field := input.validate(); field != "" {
		httpapi.WriteValidationError(response, field)
		return
	}
	id, err := handler.store.Book(request.Context(), input)
	if err != nil {
		httpapi.WriteError(response, err)
		return
	}
	httpapi.WriteJSON(response, http.StatusCreated, httpapi.CreatedRecord{ID: id})
}

func (handler *BookingHandler) registerAndBook(response http.ResponseWriter, request *http.Request) {
	var input RegistrationRequest
	fields := []string{"patient", "doctorId", "scheduledAt", "duration", "complaint"}
	if !httpapi.ReadJSON(response, request, &input, fields) {
		return
	}
	if field := input.validate(); field != "" {
		httpapi.WriteValidationError(response, field)
		return
	}
	result, err := handler.store.RegisterAndBook(request.Context(), input)
	if err != nil {
		httpapi.WriteError(response, err)
		return
	}
	httpapi.WriteJSON(response, http.StatusCreated, result)
}

func (handler *BookingHandler) reschedule(response http.ResponseWriter, request *http.Request) {
	id, ok := httpapi.ReadID(response, request)
	if !ok {
		return
	}
	var input RescheduleRequest
	if !httpapi.ReadJSON(response, request, &input, []string{"scheduledAt", "duration"}) {
		return
	}
	if field := validateVisitTime(input.ScheduledAt, input.Duration); field != "" {
		httpapi.WriteValidationError(response, field)
		return
	}
	appointment, err := handler.store.Reschedule(request.Context(), id, input)
	if err != nil {
		httpapi.WriteError(response, err)
		return
	}
	httpapi.WriteJSON(response, http.StatusOK, appointment)
}

func (handler *BookingHandler) cancel(response http.ResponseWriter, request *http.Request) {
	id, ok := httpapi.ReadID(response, request)
	if !ok {
		return
	}
	body := http.MaxBytesReader(response, request.Body, 1)
	data, err := io.ReadAll(body)
	if err != nil || len(data) != 0 {
		httpapi.WriteValidationError(response, "body")
		return
	}
	appointment, err := handler.store.Cancel(request.Context(), id)
	if err != nil {
		httpapi.WriteError(response, err)
		return
	}
	httpapi.WriteJSON(response, http.StatusOK, appointment)
}
