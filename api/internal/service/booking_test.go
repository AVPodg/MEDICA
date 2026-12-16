package service

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

type registrationRepository struct {
	BookingRepository
	calls int
	input model.RegistrationRequest
}

func (repository *registrationRepository) RegisterAndBook(_ context.Context, input model.RegistrationRequest) (model.RegisteredAppointment, error) {
	repository.calls++
	repository.input = input
	return model.RegisteredAppointment{}, model.ErrDoctorBusy
}

func TestRegisterAndBookValidatesBeforeCallingRepository(t *testing.T) {
	repository := &registrationRepository{}
	booking := NewBooking(repository)
	_, err := booking.RegisterAndBook(context.Background(), model.RegistrationRequest{})
	var invalid *model.ValidationError
	if !errors.As(err, &invalid) || invalid.Field != "patient" || repository.calls != 0 {
		t.Fatalf("expected patient validation before persistence, got error=%v calls=%d", err, repository.calls)
	}
}

func TestRegisterAndBookPreservesAtomicRepositoryOperation(t *testing.T) {
	record, name := "P1", "Patient"
	birth := model.DateFromTime(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))
	input := model.RegistrationRequest{
		Patient:  &model.PatientInput{RecordNumber: &record, FullName: &name, BirthDate: &birth},
		DoctorID: 1, ScheduledAt: time.Date(2030, 1, 7, 10, 0, 0, 0, time.FixedZone("MSK", 3*60*60)), Duration: 30 * time.Minute,
	}
	repository := &registrationRepository{}
	_, err := NewBooking(repository).RegisterAndBook(context.Background(), input)
	if !errors.Is(err, model.ErrDoctorBusy) || repository.calls != 1 || !reflect.DeepEqual(repository.input, input) {
		t.Fatalf("expected one complete registration operation and original conflict, got error=%v calls=%d", err, repository.calls)
	}
}
