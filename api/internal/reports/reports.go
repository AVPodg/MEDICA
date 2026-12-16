package reports

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/httpapi"
	"github.com/AVPodg/MEDICA/api/internal/model"
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

type Report struct {
	Columns []string `json:"columns"`
	Rows    [][]any  `json:"rows"`
	Total   int      `json:"total"`
	Limit   int      `json:"limit"`
	Offset  int      `json:"offset"`
}

type ReportRequest struct {
	Name        string
	Limit       int
	Offset      int
	DoctorID    int64
	PatientID   int64
	SpecialtyID int64
	From        time.Time
	To          time.Time
	AsOf        time.Time
	Minimum     int64
	Medication  string
}

type ReportSource interface {
	QueryReport(context.Context, ReportRequest) (Report, error)
}

func RegisterReports(mux *http.ServeMux, source ReportSource) {
	mux.HandleFunc("GET /reports/{name}", httpapi.WithRequest(func(response http.ResponseWriter, request *http.Request) {
		name := request.PathValue("name")
		definition, exists := reportDefinitions[name]
		if !exists {
			httpapi.WriteError(response, model.ErrNotFound)
			return
		}
		query, field := readReportRequest(request, name, definition)
		if field != "" {
			httpapi.WriteValidationError(response, field)
			return
		}
		report, err := source.QueryReport(request.Context(), query)
		if err != nil {
			httpapi.WriteError(response, err)
			return
		}
		httpapi.WriteJSON(response, http.StatusOK, report)
	}))
}

func readReportRequest(request *http.Request, name string, definition reportDefinition) (ReportRequest, string) {
	result := ReportRequest{Name: name, Limit: 20, Minimum: 1}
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
			id, err := httpapi.ParseID(value)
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
