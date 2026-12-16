package repository

import (
	"context"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

func (store *MemoryStore) checkBooking(input model.BookingRequest, ignoredID int64) error {
	doctor, exists := store.doctors[input.DoctorID]
	if !exists {
		return model.ErrNotFound
	}
	if !doctor.Active {
		return model.ErrInactiveDoctor
	}
	start := input.ScheduledAt.Round(time.Microsecond)
	end := start.Add(input.Duration)
	patientBusy := false
	for _, appointment := range store.appointments {
		if appointment.ID == ignoredID || appointment.Status == model.AppointmentCancelled {
			continue
		}
		otherStart := appointment.ScheduledAt
		otherEnd := otherStart.Add(appointment.Duration)
		if !start.Before(otherEnd) || !otherStart.Before(end) {
			continue
		}
		if appointment.DoctorID == input.DoctorID {
			return model.ErrDoctorBusy
		}
		if appointment.PatientID == input.PatientID {
			patientBusy = true
		}
	}
	if patientBusy {
		return model.ErrPatientBusy
	}
	return nil
}

func (store *MemoryStore) saveAppointment(input model.BookingRequest) int64 {
	store.nextAppointmentID++
	start := input.ScheduledAt
	appointment := model.Appointment{
		ID:          store.nextAppointmentID,
		PatientID:   input.PatientID,
		DoctorID:    input.DoctorID,
		ScheduledAt: start.Round(time.Microsecond).UTC(),
		Duration:    input.Duration,
		Status:      model.AppointmentScheduled,
		Complaint:   input.Complaint,
	}
	store.appointments[appointment.ID] = appointment
	return appointment.ID
}

func (store *MemoryStore) Book(_ context.Context, input model.BookingRequest) (int64, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	if _, exists := store.patients[input.PatientID]; !exists {
		return 0, model.ErrNotFound
	}
	if err := store.checkBooking(input, 0); err != nil {
		return 0, err
	}
	return store.saveAppointment(input), nil
}

func (store *MemoryStore) RegisterAndBook(_ context.Context, input model.RegistrationRequest) (model.RegisteredAppointment, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	patient := input.Patient.ApplyTo(model.Patient{})
	if err := store.checkPatient(patient); err != nil {
		return model.RegisteredAppointment{}, err
	}
	patient.ID = store.nextPatientID + 1
	booking := model.BookingRequest{
		PatientID:   patient.ID,
		DoctorID:    input.DoctorID,
		ScheduledAt: input.ScheduledAt,
		Duration:    input.Duration,
		Complaint:   input.Complaint,
	}
	if err := store.checkBooking(booking, 0); err != nil {
		return model.RegisteredAppointment{}, err
	}
	store.nextPatientID = patient.ID
	store.patients[patient.ID] = patient
	id := store.saveAppointment(booking)
	return model.RegisteredAppointment{ID: id, PatientID: patient.ID}, nil
}

func (store *MemoryStore) Reschedule(_ context.Context, id int64, input model.RescheduleRequest) (model.Appointment, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	appointment, exists := store.appointments[id]
	if !exists {
		return model.Appointment{}, model.ErrNotFound
	}
	if appointment.Status != model.AppointmentScheduled {
		return model.Appointment{}, model.ErrInvalidStatus
	}
	booking := model.BookingRequest{
		PatientID:   appointment.PatientID,
		DoctorID:    appointment.DoctorID,
		ScheduledAt: input.ScheduledAt,
		Duration:    input.Duration,
	}
	if err := store.checkBooking(booking, id); err != nil {
		return model.Appointment{}, err
	}
	start := input.ScheduledAt
	appointment.ScheduledAt = start.Round(time.Microsecond).UTC()
	appointment.Duration = input.Duration
	store.appointments[id] = appointment
	return appointment, nil
}

func (store *MemoryStore) Cancel(_ context.Context, id int64) (model.Appointment, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	appointment, exists := store.appointments[id]
	if !exists {
		return model.Appointment{}, model.ErrNotFound
	}
	if appointment.Status != model.AppointmentScheduled {
		return model.Appointment{}, model.ErrInvalidStatus
	}
	appointment.Status = model.AppointmentCancelled
	store.appointments[id] = appointment
	return appointment, nil
}
