package service

import (
	"context"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

type Clinical struct{ repository ClinicalRepository }

func NewClinical(repository ClinicalRepository) *Clinical { return &Clinical{repository: repository} }

func (service *Clinical) GetAppointment(ctx context.Context, id int64) (model.Appointment, error) {
	if field := model.ValidateID(id, "id"); field != "" {
		return model.Appointment{}, &model.ValidationError{Field: field}
	}
	return service.repository.GetAppointment(ctx, id)
}

func (service *Clinical) ListAppointments(ctx context.Context, options model.AppointmentOptions) (model.Page[model.Appointment], error) {
	if field := options.Validate(); field != "" {
		return model.Page[model.Appointment]{}, &model.ValidationError{Field: field}
	}
	return service.repository.ListAppointments(ctx, options)
}

func (service *Clinical) CloseVisit(ctx context.Context, id int64, input model.CloseVisitRequest) (model.Appointment, error) {
	if field := model.ValidateID(id, "id"); field != "" {
		return model.Appointment{}, &model.ValidationError{Field: field}
	}
	if field := input.Validate(); field != "" {
		return model.Appointment{}, &model.ValidationError{Field: field}
	}
	return service.repository.CloseVisit(ctx, id, input)
}
