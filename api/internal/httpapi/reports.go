package httpapi

import (
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/model"
	"github.com/AVPodg/MEDICA/api/internal/reports"
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

func reportHandler(source reports.ReportSource) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		name := request.PathValue("name")
		definition, exists := reports.Lookup(name)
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
		WriteJSON(response, http.StatusOK, report)
	}
}

func readReportRequest(request *http.Request, name string, definition reports.Definition) (reports.ReportRequest, string) {
	result := reports.ReportRequest{Name: name, Limit: 20, Minimum: 1}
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
			if err != nil || limit < 1 || limit > 100 {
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
			if name == "weekly-workload" {
				var err error
				moment, err = time.Parse("2006-01-02", value)
				if err != nil || moment.Weekday() != time.Monday {
					return result, field
				}
			} else {
				if !validation.ValidTimestamp(value) {
					return result, field
				}
				moment, _ = time.Parse(time.RFC3339, value)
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
