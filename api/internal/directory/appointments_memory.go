package directory

import (
	"context"
	"time"
)

func (store *MemoryStore) checkBooking(input BookingRequest, ignoredID int64) error {
	doctor, exists := store.doctors[input.DoctorID]
	if !exists {
		return ErrNotFound
	}
	if !doctor.Active {
		return ErrInactiveDoctor
	}
	start, err := time.Parse(time.RFC3339, input.ScheduledAt)
	if err != nil {
		return ErrInvalidInput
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
			return ErrDoctorBusy
		}
		if appointment.PatientID == input.PatientID {
			patientBusy = true
		}
	}
	if patientBusy {
		return ErrPatientBusy
	}
	return nil
}

func (store *MemoryStore) saveAppointment(input BookingRequest) int64 {
	store.nextAppointmentID++
	start, _ := time.Parse(time.RFC3339, input.ScheduledAt)
	appointment := Appointment{
		ID:          store.nextAppointmentID,
		PatientID:   input.PatientID,
		DoctorID:    input.DoctorID,
		ScheduledAt: start.Round(time.Microsecond).In(moscow).Format(time.RFC3339Nano),
		Duration:    input.Duration,
		Status:      "scheduled",
		Complaint:   input.Complaint,
	}
	store.appointments[appointment.ID] = appointment
	return appointment.ID
}

func (store *MemoryStore) Book(_ context.Context, input BookingRequest) (int64, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	if _, exists := store.patients[input.PatientID]; !exists {
		return 0, ErrNotFound
	}
	if err := store.checkBooking(input, 0); err != nil {
		return 0, err
	}
	return store.saveAppointment(input), nil
}

func (store *MemoryStore) RegisterAndBook(_ context.Context, input RegistrationRequest) (RegisteredAppointment, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	patient := input.Patient.applyTo(Patient{})
	if err := store.checkPatient(patient); err != nil {
		return RegisteredAppointment{}, err
	}
	patient.ID = store.nextPatientID + 1
	booking := BookingRequest{
		PatientID:   patient.ID,
		DoctorID:    input.DoctorID,
		ScheduledAt: input.ScheduledAt,
		Duration:    input.Duration,
		Complaint:   input.Complaint,
	}
	if err := store.checkBooking(booking, 0); err != nil {
		return RegisteredAppointment{}, err
	}
	store.nextPatientID = patient.ID
	store.patients[patient.ID] = patient
	id := store.saveAppointment(booking)
	return RegisteredAppointment{ID: id, PatientID: patient.ID}, nil
}

func (store *MemoryStore) Reschedule(_ context.Context, id int64, input RescheduleRequest) (Appointment, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	appointment, exists := store.appointments[id]
	if !exists {
		return Appointment{}, ErrNotFound
	}
	if appointment.Status != "scheduled" {
		return Appointment{}, ErrInvalidStatus
	}
	booking := BookingRequest{
		PatientID:   appointment.PatientID,
		DoctorID:    appointment.DoctorID,
		ScheduledAt: input.ScheduledAt,
		Duration:    input.Duration,
	}
	if err := store.checkBooking(booking, id); err != nil {
		return Appointment{}, err
	}
	start, _ := time.Parse(time.RFC3339, input.ScheduledAt)
	appointment.ScheduledAt = start.Round(time.Microsecond).In(moscow).Format(time.RFC3339Nano)
	appointment.Duration = input.Duration
	store.appointments[id] = appointment
	return appointment, nil
}

func (store *MemoryStore) Cancel(_ context.Context, id int64) (Appointment, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	appointment, exists := store.appointments[id]
	if !exists {
		return Appointment{}, ErrNotFound
	}
	if appointment.Status != "scheduled" {
		return Appointment{}, ErrInvalidStatus
	}
	appointment.Status = "cancelled"
	store.appointments[id] = appointment
	return appointment, nil
}
