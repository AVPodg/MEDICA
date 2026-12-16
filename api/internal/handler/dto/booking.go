package dto

import (
	"errors"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

type BookingRequest struct {
	PatientID   int64  `json:"patientId"`
	DoctorID    int64  `json:"doctorId"`
	ScheduledAt string `json:"scheduledAt"`
	Duration    int    `json:"duration"`
	Complaint   string `json:"complaint"`
}

func (input BookingRequest) Model() (model.BookingRequest, error) {
	start, duration, err := visitValues(input.ScheduledAt, input.Duration)
	return model.BookingRequest{PatientID: input.PatientID, DoctorID: input.DoctorID, ScheduledAt: start, Duration: duration, Complaint: input.Complaint}, err
}

type RegistrationRequest struct {
	Patient     *PatientInput `json:"patient"`
	DoctorID    int64         `json:"doctorId"`
	ScheduledAt string        `json:"scheduledAt"`
	Duration    int           `json:"duration"`
	Complaint   string        `json:"complaint"`
}

func (input RegistrationRequest) Model() (model.RegistrationRequest, error) {
	if input.Patient == nil {
		return model.RegistrationRequest{}, &model.ValidationError{Field: "patient"}
	}
	patient, err := input.Patient.Model()
	if err != nil {
		var invalid *model.ValidationError
		if errors.As(err, &invalid) {
			return model.RegistrationRequest{}, &model.ValidationError{Field: "patient." + invalid.Field}
		}
		return model.RegistrationRequest{}, err
	}
	start, duration, err := visitValues(input.ScheduledAt, input.Duration)
	return model.RegistrationRequest{Patient: &patient, DoctorID: input.DoctorID, ScheduledAt: start, Duration: duration, Complaint: input.Complaint}, err
}

type RescheduleRequest struct {
	ScheduledAt string `json:"scheduledAt"`
	Duration    int    `json:"duration"`
}

func (input RescheduleRequest) Model() (model.RescheduleRequest, error) {
	start, duration, err := visitValues(input.ScheduledAt, input.Duration)
	return model.RescheduleRequest{ScheduledAt: start, Duration: duration}, err
}
