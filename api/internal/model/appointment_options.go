package model

import (
	"time"
)

type AppointmentOptions struct {
	Page      ListOptions
	PatientID *int64
	DoctorID  *int64
	Status    AppointmentStatus
	From      *time.Time
	To        *time.Time
}
