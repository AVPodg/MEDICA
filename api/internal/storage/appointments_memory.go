package storage

import (
	"context"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/appointments"
	"github.com/AVPodg/MEDICA/api/internal/directory"
	"github.com/AVPodg/MEDICA/api/internal/model"
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

func (store *MemoryStore) checkBooking(input appointments.BookingRequest, ignoredID int64) error {
	doctor, exists := store.doctors[input.DoctorID]
	if !exists {
		return model.ErrNotFound
	}
	if !doctor.Active {
		return model.ErrInactiveDoctor
	}
	start, err := time.Parse(time.RFC3339, input.ScheduledAt)
	if err != nil {
		return model.ErrInvalidInput
	}
	start = start.Round(time.Microsecond)
	end := start.Add(time.Duration(input.Duration) * time.Minute)
	patientBusy := false
	for _, appointment := range store.appointments {
		if appointment.ID == ignoredID || appointment.Status == "cancelled" {
			continue
		}
		otherStart, _ := time.Parse(time.RFC3339, appointment.ScheduledAt)
		otherEnd := otherStart.Add(time.Duration(appointment.Duration) * time.Minute)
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

func (store *MemoryStore) saveAppointment(input appointments.BookingRequest) int64 {
	store.nextAppointmentID++
	start, _ := time.Parse(time.RFC3339, input.ScheduledAt)
	appointment := appointments.Appointment{
		ID:          store.nextAppointmentID,
		PatientID:   input.PatientID,
		DoctorID:    input.DoctorID,
		ScheduledAt: start.Round(time.Microsecond).In(validation.Moscow).Format(time.RFC3339Nano),
		Duration:    input.Duration,
		Status:      "scheduled",
		Complaint:   input.Complaint,
	}
	store.appointments[appointment.ID] = appointment
	return appointment.ID
}

func (store *MemoryStore) Book(_ context.Context, input appointments.BookingRequest) (int64, error) {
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

func (store *MemoryStore) RegisterAndBook(_ context.Context, input appointments.RegistrationRequest) (appointments.RegisteredAppointment, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	patient := input.Patient.ApplyTo(directory.Patient{})
	if err := store.checkPatient(patient); err != nil {
		return appointments.RegisteredAppointment{}, err
	}
	patient.ID = store.nextPatientID + 1
	booking := appointments.BookingRequest{
		PatientID:   patient.ID,
		DoctorID:    input.DoctorID,
		ScheduledAt: input.ScheduledAt,
		Duration:    input.Duration,
		Complaint:   input.Complaint,
	}
	if err := store.checkBooking(booking, 0); err != nil {
		return appointments.RegisteredAppointment{}, err
	}
	store.nextPatientID = patient.ID
	store.patients[patient.ID] = patient
	id := store.saveAppointment(booking)
	return appointments.RegisteredAppointment{ID: id, PatientID: patient.ID}, nil
}

func (store *MemoryStore) Reschedule(_ context.Context, id int64, input appointments.RescheduleRequest) (appointments.Appointment, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	appointment, exists := store.appointments[id]
	if !exists {
		return appointments.Appointment{}, model.ErrNotFound
	}
	if appointment.Status != "scheduled" {
		return appointments.Appointment{}, model.ErrInvalidStatus
	}
	booking := appointments.BookingRequest{
		PatientID:   appointment.PatientID,
		DoctorID:    appointment.DoctorID,
		ScheduledAt: input.ScheduledAt,
		Duration:    input.Duration,
	}
	if err := store.checkBooking(booking, id); err != nil {
		return appointments.Appointment{}, err
	}
	start, _ := time.Parse(time.RFC3339, input.ScheduledAt)
	appointment.ScheduledAt = start.Round(time.Microsecond).In(validation.Moscow).Format(time.RFC3339Nano)
	appointment.Duration = input.Duration
	store.appointments[id] = appointment
	return appointment, nil
}

func (store *MemoryStore) Cancel(_ context.Context, id int64) (appointments.Appointment, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	appointment, exists := store.appointments[id]
	if !exists {
		return appointments.Appointment{}, model.ErrNotFound
	}
	if appointment.Status != "scheduled" {
		return appointments.Appointment{}, model.ErrInvalidStatus
	}
	appointment.Status = "cancelled"
	store.appointments[id] = appointment
	return appointment, nil
}
