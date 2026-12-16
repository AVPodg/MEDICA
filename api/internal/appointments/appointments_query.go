package appointments

import (
	"net/http"
	"strconv"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/httpapi"
	"github.com/AVPodg/MEDICA/api/internal/model"
)

type AppointmentOptions struct {
	Page      model.ListOptions
	PatientID *int64
	DoctorID  *int64
	Status    string
	From      *time.Time
	To        *time.Time
}

func readAppointmentOptions(request *http.Request) (AppointmentOptions, string) {
	options := AppointmentOptions{Page: model.ListOptions{Limit: 20, Sort: "id"}}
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
			id, err := httpapi.ParseID(value)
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
			if validateVisitTime(value, 30) != "" {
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
