package handler

import (
	"io"
	"net/http"

	"github.com/AVPodg/MEDICA/api/internal/handler/dto"
	"github.com/AVPodg/MEDICA/api/internal/service"
)

type bookingHandler struct{ service *service.Booking }

func (handler *bookingHandler) book(response http.ResponseWriter, request *http.Request) {
	var input dto.BookingRequest
	fields := []string{"patientId", "doctorId", "scheduledAt", "duration", "complaint"}
	if !ReadJSON(response, request, &input, fields) {
		return
	}
	command, err := input.Model()
	if err != nil {
		WriteError(response, err)
		return
	}
	id, err := handler.service.Book(request.Context(), command)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusCreated, CreatedRecord{ID: id})
}

func (handler *bookingHandler) registerAndBook(response http.ResponseWriter, request *http.Request) {
	var input dto.RegistrationRequest
	fields := []string{"patient", "doctorId", "scheduledAt", "duration", "complaint"}
	if !ReadJSON(response, request, &input, fields) {
		return
	}
	command, err := input.Model()
	if err != nil {
		WriteError(response, err)
		return
	}
	result, err := handler.service.RegisterAndBook(request.Context(), command)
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
	var input dto.RescheduleRequest
	if !ReadJSON(response, request, &input, []string{"scheduledAt", "duration"}) {
		return
	}
	command, err := input.Model()
	if err != nil {
		WriteError(response, err)
		return
	}
	appointment, err := handler.service.Reschedule(request.Context(), id, command)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, dto.AppointmentResponse(appointment))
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
	appointment, err := handler.service.Cancel(request.Context(), id)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, dto.AppointmentResponse(appointment))
}
