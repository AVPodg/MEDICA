package directory

import (
	"context"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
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
	Patient     *PatientInput `json:"patient"`
	DoctorID    int64         `json:"doctorId"`
	ScheduledAt string        `json:"scheduledAt"`
	Duration    int           `json:"duration"`
	Complaint   string        `json:"complaint"`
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

var offsetPattern = regexp.MustCompile(`(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)
var moscow = time.FixedZone("Europe/Moscow", 3*60*60)

func validateVisitTime(scheduledAt string, duration int) string {
	if strings.Contains(scheduledAt, ",") || !offsetPattern.MatchString(scheduledAt) {
		return "scheduledAt"
	}
	if _, err := time.Parse(time.RFC3339, scheduledAt); err != nil {
		return "scheduledAt"
	}
	if duration < 10 || duration > 240 {
		return "duration"
	}
	return ""
}

func (input BookingRequest) validate() string {
	if input.PatientID < 1 || input.PatientID > maximumID {
		return "patientId"
	}
	if input.DoctorID < 1 || input.DoctorID > maximumID {
		return "doctorId"
	}
	if !validOptionalText(input.Complaint, 0) {
		return "complaint"
	}
	return validateVisitTime(input.ScheduledAt, input.Duration)
}

func (input RegistrationRequest) validate() string {
	if input.Patient == nil {
		return "patient"
	}
	if field := input.Patient.validateCreation(); field != "" {
		return "patient." + field
	}
	if input.DoctorID < 1 || input.DoctorID > maximumID {
		return "doctorId"
	}
	if !validOptionalText(input.Complaint, 0) {
		return "complaint"
	}
	return validateVisitTime(input.ScheduledAt, input.Duration)
}

type BookingHandler struct{ store BookingStore }

func RegisterAppointments(mux *http.ServeMux, store BookingStore) {
	handler := &BookingHandler{store: store}
	mux.HandleFunc("POST /appointments", withRequest(handler.book))
	mux.HandleFunc("POST /appointments/register-and-book", withRequest(handler.registerAndBook))
	mux.HandleFunc("POST /appointments/{id}/reschedule", withRequest(handler.reschedule))
	mux.HandleFunc("POST /appointments/{id}/cancel", withRequest(handler.cancel))
}

func (handler *BookingHandler) book(response http.ResponseWriter, request *http.Request) {
	var input BookingRequest
	fields := []string{"patientId", "doctorId", "scheduledAt", "duration", "complaint"}
	if !readJSON(response, request, &input, fields) {
		return
	}
	if field := input.validate(); field != "" {
		writeValidationError(response, field)
		return
	}
	id, err := handler.store.Book(request.Context(), input)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusCreated, createdRecord{ID: id})
}

func (handler *BookingHandler) registerAndBook(response http.ResponseWriter, request *http.Request) {
	var input RegistrationRequest
	fields := []string{"patient", "doctorId", "scheduledAt", "duration", "complaint"}
	if !readJSON(response, request, &input, fields) {
		return
	}
	if field := input.validate(); field != "" {
		writeValidationError(response, field)
		return
	}
	result, err := handler.store.RegisterAndBook(request.Context(), input)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusCreated, result)
}

func (handler *BookingHandler) reschedule(response http.ResponseWriter, request *http.Request) {
	id, ok := readID(response, request)
	if !ok {
		return
	}
	var input RescheduleRequest
	if !readJSON(response, request, &input, []string{"scheduledAt", "duration"}) {
		return
	}
	if field := validateVisitTime(input.ScheduledAt, input.Duration); field != "" {
		writeValidationError(response, field)
		return
	}
	appointment, err := handler.store.Reschedule(request.Context(), id, input)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, appointment)
}

func (handler *BookingHandler) cancel(response http.ResponseWriter, request *http.Request) {
	id, ok := readID(response, request)
	if !ok {
		return
	}
	body := http.MaxBytesReader(response, request.Body, 1)
	data, err := io.ReadAll(body)
	if err != nil || len(data) != 0 {
		writeValidationError(response, "body")
		return
	}
	appointment, err := handler.store.Cancel(request.Context(), id)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, appointment)
}
