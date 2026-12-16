package service

import (
	"context"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/model"
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

type Reports struct{ repository ReportRepository }

func NewReports(repository ReportRepository) *Reports { return &Reports{repository: repository} }

func (service *Reports) QueryReport(ctx context.Context, request model.ReportRequest) (model.Report, error) {
	definition, exists := LookupReport(request.Name)
	if !exists {
		return model.Report{}, model.ErrNotFound
	}
	if request.Limit < 1 || request.Limit > model.MaximumPageLimit {
		return model.Report{}, &model.ValidationError{Field: "limit"}
	}
	if request.Offset < 0 {
		return model.Report{}, &model.ValidationError{Field: "offset"}
	}
	for _, field := range definition.Required {
		invalid := false
		switch field {
		case "doctorId":
			invalid = model.ValidateID(request.DoctorID, field) != ""
		case "patientId":
			invalid = model.ValidateID(request.PatientID, field) != ""
		case "specialtyId":
			invalid = model.ValidateID(request.SpecialtyID, field) != ""
		case "from":
			invalid = request.From.IsZero()
		case "to":
			invalid = request.To.IsZero()
		case "asOf":
			invalid = request.AsOf.IsZero()
		case "medication":
			invalid = !validation.ValidRequiredText(request.Medication, 0)
		}
		if invalid {
			return model.Report{}, &model.ValidationError{Field: field}
		}
	}
	if !request.From.IsZero() && !request.From.Before(request.To) {
		return model.Report{}, &model.ValidationError{Field: "to"}
	}
	if request.Name == model.ReportWeeklyWorkload {
		for _, value := range []struct {
			field  string
			moment time.Time
		}{{"from", request.From}, {"to", request.To}} {
			if value.moment.Weekday() != time.Monday || !value.moment.Equal(model.DateFromTime(value.moment).Time()) {
				return model.Report{}, &model.ValidationError{Field: value.field}
			}
		}
	}
	if request.Name == model.ReportFrequentDiagnoses && request.Minimum < 1 {
		return model.Report{}, &model.ValidationError{Field: "minimum"}
	}
	return service.repository.QueryReport(ctx, request)
}
