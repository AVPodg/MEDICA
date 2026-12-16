package handler

import (
	"net/http"
	"strconv"

	"github.com/AVPodg/MEDICA/api/internal/handler/dto"
	"github.com/AVPodg/MEDICA/api/internal/model"
	"github.com/AVPodg/MEDICA/api/internal/service"
)

type clinicalHandler struct{ service *service.Clinical }

func (handler *clinicalHandler) getAppointment(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	appointment, err := handler.service.GetAppointment(request.Context(), id)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, dto.AppointmentResponse(appointment))
}

func (handler *clinicalHandler) closeVisit(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	var input dto.CloseVisitRequest
	if !ReadJSON(response, request, &input, []string{"conclusion", "diagnoses", "prescriptions"}) {
		return
	}
	appointment, err := handler.service.CloseVisit(request.Context(), id, input.Model())
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, dto.AppointmentResponse(appointment))
}

func (handler *clinicalHandler) listAppointments(response http.ResponseWriter, request *http.Request) {
	options, field := readAppointmentOptions(request)
	if field != "" {
		WriteValidationError(response, field)
		return
	}
	page, err := handler.service.ListAppointments(request.Context(), options)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, dto.AppointmentPage(page))
}

func readAppointmentOptions(request *http.Request) (model.AppointmentOptions, string) {
	options := model.AppointmentOptions{Page: model.ListOptions{Limit: model.DefaultPageLimit, Sort: "id"}}
	for name, values := range request.URL.Query() {
		if len(values) != 1 {
			return options, name
		}
		value := values[0]
		switch name {
		case "limit":
			limit, err := strconv.Atoi(value)
			if err != nil || limit < 1 || limit > model.MaximumPageLimit {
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
			if !model.AppointmentStatus(value).Valid() {
				return options, name
			}
			options.Status = model.AppointmentStatus(value)
		case "from", "to":
			moment, err := dto.ParseTimestamp(value, name)
			if err != nil {
				return options, name
			}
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
