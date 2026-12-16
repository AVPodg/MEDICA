package model

import "time"

type Appointment struct {
	ID          int64             `json:"id"`
	PatientID   int64             `json:"patientId"`
	DoctorID    int64             `json:"doctorId"`
	ScheduledAt time.Time         `json:"scheduledAt"`
	Duration    time.Duration     `json:"duration"`
	Status      AppointmentStatus `json:"status"`
	Complaint   string            `json:"complaint"`
	Result      *ClinicalResult   `json:"result"`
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
