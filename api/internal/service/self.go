package service

import (
	"context"
	"crypto/rand"
	"errors"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/model"
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

type SelfRepository interface {
	CreatePatient(context.Context, model.Patient) (int64, error)
	Identify(context.Context, string, model.Date) (model.Patient, error)
	OwnVisits(context.Context, int64) ([]model.Appointment, error)
	OwnVisit(context.Context, int64, int64) (model.Appointment, error)
	GetDoctor(context.Context, int64) (model.Doctor, error)
	FreeSlots(context.Context, int64, int64, time.Time, time.Duration, int64) ([]string, error)
	Book(context.Context, model.BookingRequest) (int64, error)
	ChangeOwnVisit(context.Context, int64, int64, *time.Time) error
}

type Self struct{ store SelfRepository }

func NewSelf(store SelfRepository) Self { return Self{store: store} }

func (s Self) Visits(ctx context.Context, patientID int64) ([]model.Appointment, error) {
	return s.store.OwnVisits(ctx, patientID)
}

const slotLength = 30 * time.Minute

func (s Self) Register(ctx context.Context, input model.PatientInput) (model.Patient, error) {
	for attempt := 0; attempt < 5; attempt++ {
		number := "МК-" + rand.Text()[:12]
		input.RecordNumber = &number
		if field := input.ValidateCreation(); field != "" {
			return model.Patient{}, &model.ValidationError{Field: field}
		}
		patient := input.ApplyTo(model.Patient{})
		id, err := s.store.CreatePatient(ctx, patient)
		if errors.Is(err, model.ErrDuplicate) {
			continue
		}
		patient.ID = id
		return patient, err
	}
	return model.Patient{}, model.ErrDuplicate
}

func (s Self) Identify(ctx context.Context, number string, birth model.Date) (model.Patient, error) {
	input := model.PatientInput{RecordNumber: &number, BirthDate: &birth}
	if field := input.ValidateChanges(); field != "" {
		return model.Patient{}, &model.ValidationError{Field: field}
	}
	return s.store.Identify(ctx, number, birth)
}

func (s Self) upcoming(ctx context.Context, patientID, id int64) (model.Appointment, error) {
	visit, err := s.store.OwnVisit(ctx, patientID, id)
	if err != nil {
		return visit, err
	}
	if visit.Status != model.AppointmentScheduled || !visit.ScheduledAt.After(time.Now()) {
		return visit, model.ErrInvalidStatus
	}
	return visit, nil
}

func (s Self) Slots(ctx context.Context, patientID, doctorID int64, day model.Date, moveID *int64) ([]string, error) {
	if field := model.ValidateID(doctorID, "doctorId"); field != "" {
		return nil, &model.ValidationError{Field: field}
	}
	date := day.Time()
	start := time.Date(date.Year(), date.Month(), date.Day(), 8, 0, 0, 0, validation.Moscow)
	duration := slotLength
	var ignore int64
	if moveID != nil {
		if field := model.ValidateID(*moveID, "appointmentId"); field != "" {
			return nil, &model.ValidationError{Field: field}
		}
		visit, err := s.upcoming(ctx, patientID, *moveID)
		if err != nil {
			return nil, err
		}
		if visit.DoctorID != doctorID {
			return nil, model.ErrNotFound
		}
		ignore = visit.ID
		duration = visit.Duration
	}
	doctor, err := s.store.GetDoctor(ctx, doctorID)
	if err != nil {
		return nil, err
	}
	if !doctor.Active {
		return nil, model.ErrInactiveDoctor
	}
	return s.store.FreeSlots(ctx, patientID, doctorID, start, duration, ignore)
}

func validSlot(start time.Time, duration time.Duration, now time.Time) bool {
	local := start.In(validation.Moscow)
	return start.After(now) && local.Year() <= 9999 && local.Hour() >= 8 && local.Minute()%30 == 0 &&
		local.Second() == 0 && local.Nanosecond() == 0 &&
		time.Duration(local.Hour()*60+local.Minute())*time.Minute+duration <= 20*time.Hour
}

func (s Self) Book(ctx context.Context, patientID, doctorID int64, start time.Time, complaint string) (int64, error) {
	input := model.BookingRequest{PatientID: patientID, DoctorID: doctorID, ScheduledAt: start, Duration: slotLength, Complaint: complaint}
	if field := input.Validate(); field != "" {
		return 0, &model.ValidationError{Field: field}
	}
	if !validSlot(start, slotLength, time.Now()) {
		return 0, &model.ValidationError{Field: "scheduledAt"}
	}
	return s.store.Book(ctx, input)
}

// Отсутствие нового времени означает отмену. Врач и длительность остаются прежними.
func (s Self) Change(ctx context.Context, patientID, id int64, start *time.Time) error {
	visit, err := s.upcoming(ctx, patientID, id)
	if err != nil {
		return err
	}
	if start != nil && !validSlot(*start, visit.Duration, time.Now()) {
		return &model.ValidationError{Field: "scheduledAt"}
	}
	return s.store.ChangeOwnVisit(ctx, patientID, id, start)
}
