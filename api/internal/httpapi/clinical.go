package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/appointments"
	"github.com/AVPodg/MEDICA/api/internal/model"
)

type clinicalHandler struct{ store appointments.ClinicalStore }

func (handler *clinicalHandler) getAppointment(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	appointment, err := handler.store.GetAppointment(request.Context(), id)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, appointment)
}

func (handler *clinicalHandler) closeVisit(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	var input appointments.CloseVisitRequest
	if !ReadJSON(response, request, &input, []string{"conclusion", "diagnoses", "prescriptions"}) {
		return
	}
	if field := input.Validate(); field != "" {
		WriteValidationError(response, field)
		return
	}
	appointment, err := handler.store.CloseVisit(request.Context(), id, input)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, appointment)
}

func (handler *clinicalHandler) listAppointments(response http.ResponseWriter, request *http.Request) {
	options, field := readAppointmentOptions(request)
	if field != "" {
		WriteValidationError(response, field)
		return
	}
	page, err := handler.store.ListAppointments(request.Context(), options)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, page)
}

func readAppointmentOptions(request *http.Request) (appointments.AppointmentOptions, string) {
	options := appointments.AppointmentOptions{Page: model.ListOptions{Limit: 20, Sort: "id"}}
	for name, values := range request.URL.Query() {
		if len(values) != 1 {
			return options, name
		}
		value := values[0]
		switch name {
		case "limit":
			limit, err := strconv.Atoi(value)
			if err != nil || limit < 1 || limit > 100 {
				return options, name
			}
			options.Page.Limit = limit
		case "offset":
			offset, err := strconv.Atoi(value)
			if err != nil || offset < 0 {
				return options, name
			}
			options.Page.Offset = offset
		case "sort":
			if value != "id" && value != "-id" && value != "scheduledAt" && value != "-scheduledAt" {
				return options, name
			}
			options.Page.Sort = value
		case "patientId", "doctorId":
			id, err := ParseID(value)
			if err != nil {
				return options, name
			}
			if name == "patientId" {
				options.PatientID = &id
			} else {
				options.DoctorID = &id
			}
		case "status":
			if value != "scheduled" && value != "completed" && value != "cancelled" {
				return options, name
			}
			options.Status = value
		case "from", "to":
			if appointments.ValidateVisitTime(value, 30) != "" {
				return options, name
			}
			moment, _ := time.Parse(time.RFC3339, value)
			moment = moment.UTC()
			if name == "from" {
				options.From = &moment
			} else {
				options.To = &moment
			}
		default:
			return options, name
		}
	}
	if (options.From == nil) != (options.To == nil) {
		return options, "from"
	}
	if options.From != nil && !options.From.Before(*options.To) {
		return options, "to"
	}
	return options, ""
}
