package httpapi

import (
	"io"
	"net/http"

	"github.com/AVPodg/MEDICA/api/internal/appointments"
)

type bookingHandler struct{ store appointments.BookingStore }

func (handler *bookingHandler) book(response http.ResponseWriter, request *http.Request) {
	var input appointments.BookingRequest
	fields := []string{"patientId", "doctorId", "scheduledAt", "duration", "complaint"}
	if !ReadJSON(response, request, &input, fields) {
		return
	}
	if field := input.Validate(); field != "" {
		WriteValidationError(response, field)
		return
	}
	id, err := handler.store.Book(request.Context(), input)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusCreated, CreatedRecord{ID: id})
}

func (handler *bookingHandler) registerAndBook(response http.ResponseWriter, request *http.Request) {
	var input appointments.RegistrationRequest
	fields := []string{"patient", "doctorId", "scheduledAt", "duration", "complaint"}
	if !ReadJSON(response, request, &input, fields) {
		return
	}
	if field := input.Validate(); field != "" {
		WriteValidationError(response, field)
		return
	}
	result, err := handler.store.RegisterAndBook(request.Context(), input)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusCreated, result)
}

func (handler *bookingHandler) reschedule(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	var input appointments.RescheduleRequest
	if !ReadJSON(response, request, &input, []string{"scheduledAt", "duration"}) {
		return
	}
	if field := appointments.ValidateVisitTime(input.ScheduledAt, input.Duration); field != "" {
		WriteValidationError(response, field)
		return
	}
	appointment, err := handler.store.Reschedule(request.Context(), id, input)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, appointment)
}

func (handler *bookingHandler) cancel(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	body := http.MaxBytesReader(response, request.Body, 1)
	data, err := io.ReadAll(body)
	if err != nil || len(data) != 0 {
		WriteValidationError(response, "body")
		return
	}
	appointment, err := handler.store.Cancel(request.Context(), id)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, appointment)
}
