package handler

import (
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/handler/dto"
	"github.com/AVPodg/MEDICA/api/internal/model"
	"github.com/AVPodg/MEDICA/api/internal/service"
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

func reportHandler(source *service.Reports) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		name := model.ReportName(request.PathValue("name"))
		definition, exists := service.LookupReport(name)
		if !exists {
			WriteError(response, model.ErrNotFound)
			return
		}
		query, field := readReportRequest(request, name, definition)
		if field != "" {
			WriteValidationError(response, field)
			return
		}
		report, err := source.QueryReport(request.Context(), query)
		if err != nil {
			WriteError(response, err)
			return
		}
		WriteJSON(response, http.StatusOK, dto.ReportResponse(report))
	}
}

func readReportRequest(request *http.Request, name model.ReportName, definition model.ReportDefinition) (model.ReportRequest, string) {
	result := model.ReportRequest{Name: name, Limit: model.DefaultPageLimit, Minimum: 1}
	query := request.URL.Query()
	for _, field := range definition.Required {
		if query.Get(field) == "" {
			return result, field
		}
	}
	for field, values := range query {
		if len(values) != 1 {
			return result, field
		}
		if field != "limit" && field != "offset" && !slices.Contains(definition.Required, field) && !slices.Contains(definition.Optional, field) {
			return result, field
		}
		value := values[0]
		switch field {
		case "limit":
			limit, err := strconv.Atoi(value)
			if err != nil || limit < 1 || limit > model.MaximumPageLimit {
				return result, field
			}
			result.Limit = limit
		case "offset":
			offset, err := strconv.Atoi(value)
			if err != nil || offset < 0 {
				return result, field
			}
			result.Offset = offset
		case "doctorId", "patientId", "specialtyId":
			id, err := ParseID(value)
			if err != nil {
				return result, field
			}
			switch field {
			case "doctorId":
				result.DoctorID = id
			case "patientId":
				result.PatientID = id
			case "specialtyId":
				result.SpecialtyID = id
			}
		case "minimum":
			minimum, err := strconv.ParseInt(value, 10, 64)
			if err != nil || minimum < 1 {
				return result, field
			}
			result.Minimum = minimum
		case "medication":
			if !validation.ValidRequiredText(value, 0) {
				return result, field
			}
			result.Medication = value
		case "from", "to", "asOf":
			var moment time.Time
			if name == model.ReportWeeklyWorkload {
				date, err := dto.ParseDate(value, field)
				if err != nil || date.Time().Weekday() != time.Monday {
					return result, field
				}
				moment = date.Time()
			} else {
				parsed, err := dto.ParseTimestamp(value, field)
				if err != nil {
					return result, field
				}
				moment = parsed
			}
			switch field {
			case "from":
				result.From = moment
			case "to":
				result.To = moment
			case "asOf":
				result.AsOf = moment
			}
		}
	}
	if !result.From.IsZero() && !result.From.Before(result.To) {
		return result, "to"
	}
	return result, ""
}
