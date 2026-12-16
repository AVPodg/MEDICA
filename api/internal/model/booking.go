package model

import (
	"time"

	"github.com/AVPodg/MEDICA/api/internal/validation"
)

type BookingRequest struct {
	PatientID   int64         `json:"patientId"`
	DoctorID    int64         `json:"doctorId"`
	ScheduledAt time.Time     `json:"scheduledAt"`
	Duration    time.Duration `json:"duration"`
	Complaint   string        `json:"complaint"`
}

type RegistrationRequest struct {
	Patient     *PatientInput `json:"patient"`
	DoctorID    int64         `json:"doctorId"`
	ScheduledAt time.Time     `json:"scheduledAt"`
	Duration    time.Duration `json:"duration"`
	Complaint   string        `json:"complaint"`
}

type RescheduleRequest struct {
	ScheduledAt time.Time     `json:"scheduledAt"`
	Duration    time.Duration `json:"duration"`
}

type RegisteredAppointment struct {
	ID        int64 `json:"id"`
	PatientID int64 `json:"patientId"`
}

func ValidateVisitTime(scheduledAt time.Time, duration time.Duration) string {
	if scheduledAt.IsZero() || scheduledAt.Year() < 1 || scheduledAt.Year() > 9999 {
		return "scheduledAt"
	}
	if duration < MinimumVisitDuration || duration > MaximumVisitDuration || duration%time.Minute != 0 {
		return "duration"
	}
	return ""
}

func (input BookingRequest) Validate() string {
	if input.PatientID < 1 || input.PatientID > validation.MaximumID {
		return "patientId"
	}
	if input.DoctorID < 1 || input.DoctorID > validation.MaximumID {
		return "doctorId"
	}
	if !validation.ValidOptionalText(input.Complaint, 0) {
		return "complaint"
	}
	return ValidateVisitTime(input.ScheduledAt, input.Duration)
}

func (input RegistrationRequest) Validate() string {
	if input.Patient == nil {
		return "patient"
	}
	if field := input.Patient.ValidateCreation(); field != "" {
		return "patient." + field
	}
	if input.DoctorID < 1 || input.DoctorID > validation.MaximumID {
		return "doctorId"
	}
	if !validation.ValidOptionalText(input.Complaint, 0) {
		return "complaint"
	}
	return ValidateVisitTime(input.ScheduledAt, input.Duration)
}
