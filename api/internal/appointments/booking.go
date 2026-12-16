package appointments

import (
	"context"

	"github.com/AVPodg/MEDICA/api/internal/directory"
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

type BookingStore interface {
	Book(context.Context, BookingRequest) (int64, error)
	RegisterAndBook(context.Context, RegistrationRequest) (RegisteredAppointment, error)
	Reschedule(context.Context, int64, RescheduleRequest) (Appointment, error)
	Cancel(context.Context, int64) (Appointment, error)
}

type BookingRequest struct {
	PatientID   int64  `json:"patientId"`
	DoctorID    int64  `json:"doctorId"`
	ScheduledAt string `json:"scheduledAt"`
	Duration    int    `json:"duration"`
	Complaint   string `json:"complaint"`
}

type RegistrationRequest struct {
	Patient     *directory.PatientInput `json:"patient"`
	DoctorID    int64                   `json:"doctorId"`
	ScheduledAt string                  `json:"scheduledAt"`
	Duration    int                     `json:"duration"`
	Complaint   string                  `json:"complaint"`
}

type RescheduleRequest struct {
	ScheduledAt string `json:"scheduledAt"`
	Duration    int    `json:"duration"`
}

type RegisteredAppointment struct {
	ID        int64 `json:"id"`
	PatientID int64 `json:"patientId"`
}

type Appointment struct {
	ID          int64           `json:"id"`
	PatientID   int64           `json:"patientId"`
	DoctorID    int64           `json:"doctorId"`
	ScheduledAt string          `json:"scheduledAt"`
	Duration    int             `json:"duration"`
	Status      string          `json:"status"`
	Complaint   string          `json:"complaint"`
	Result      *ClinicalResult `json:"result"`
}

type ClinicalResult struct {
	Conclusion    *string          `json:"conclusion"`
	Diagnoses     []VisitDiagnosis `json:"diagnoses"`
	Prescriptions []Prescription   `json:"prescriptions"`
}

type VisitDiagnosis struct {
	DiagnosisID int64  `json:"diagnosisId"`
	Primary     bool   `json:"primary"`
	Note        string `json:"note"`
}

type Prescription struct {
	Medication   string  `json:"medication"`
	Dose         float64 `json:"dose"`
	Unit         string  `json:"unit"`
	TimesPerDay  int     `json:"timesPerDay"`
	Days         int     `json:"days"`
	Instructions string  `json:"instructions"`
}

func ValidateVisitTime(scheduledAt string, duration int) string {
	if !validation.ValidTimestamp(scheduledAt) {
		return "scheduledAt"
	}
	if duration < 10 || duration > 240 {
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
