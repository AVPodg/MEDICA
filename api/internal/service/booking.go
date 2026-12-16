package service

import (
	"context"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

type Booking struct{ repository BookingRepository }

func NewBooking(repository BookingRepository) *Booking { return &Booking{repository: repository} }

func (service *Booking) Book(ctx context.Context, input model.BookingRequest) (int64, error) {
	if field := input.Validate(); field != "" {
		return 0, &model.ValidationError{Field: field}
	}
	return service.repository.Book(ctx, input)
}

func (service *Booking) RegisterAndBook(ctx context.Context, input model.RegistrationRequest) (model.RegisteredAppointment, error) {
	if field := input.Validate(); field != "" {
		return model.RegisteredAppointment{}, &model.ValidationError{Field: field}
	}
	return service.repository.RegisterAndBook(ctx, input)
}

func (service *Booking) Reschedule(ctx context.Context, id int64, input model.RescheduleRequest) (model.Appointment, error) {
	if field := model.ValidateID(id, "id"); field != "" {
		return model.Appointment{}, &model.ValidationError{Field: field}
	}
	if field := model.ValidateVisitTime(input.ScheduledAt, input.Duration); field != "" {
		return model.Appointment{}, &model.ValidationError{Field: field}
	}
	return service.repository.Reschedule(ctx, id, input)
}

func (service *Booking) Cancel(ctx context.Context, id int64) (model.Appointment, error) {
	if field := model.ValidateID(id, "id"); field != "" {
		return model.Appointment{}, &model.ValidationError{Field: field}
	}
	return service.repository.Cancel(ctx, id)
}
