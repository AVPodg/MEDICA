package appointments

import (
	"time"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

type AppointmentOptions struct {
	Page      model.ListOptions
	PatientID *int64
	DoctorID  *int64
	Status    string
	From      *time.Time
	To        *time.Time
}
