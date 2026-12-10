package dataset

import (
	"fmt"
	"time"
)

type Source struct {
	File string
	Line int
}

func (source Source) Error(field, reason string) error {
	return fmt.Errorf("%s:%d: %s: %s", source.File, source.Line, field, reason)
}

type Specialty struct {
	Source
	Key  string
	Name string
}

type Doctor struct {
	Source
	Key          string
	SpecialtyKey string
	License      string
	Name         string
	Active       bool
}

type Patient struct {
	Source
	Key          string
	RecordNumber string
	Name         string
	BirthDate    string
	Phone        string
}

type Diagnosis struct {
	Source
	Key  string
	Code string
	Name string
}

type Appointment struct {
	Source
	Key          string
	PatientKey   string
	DoctorKey    string
	Start        time.Time
	Duration     int
	Status       string
	Complaint    string
	DiagnosisKey string
	Conclusion   string
}

type Prescription struct {
	Source
	AppointmentKey string
	Medication     string
	Dose           float64
	Unit           string
	TimesPerDay    int
	Days           int
	Instructions   string
}

type Batch struct {
	Specialties   []Specialty
	Doctors       []Doctor
	Patients      []Patient
	Diagnoses     []Diagnosis
	Appointments  []Appointment
	Prescriptions []Prescription
}

type Counts struct {
	Specialties          int `json:"specialties"`
	Doctors              int `json:"doctors"`
	Patients             int `json:"patients"`
	Diagnoses            int `json:"diagnoses"`
	Appointments         int `json:"appointments"`
	AppointmentDiagnoses int `json:"appointment_diagnoses"`
	Conclusions          int `json:"medical_conclusions"`
	Prescriptions        int `json:"prescriptions"`
}

func (batch *Batch) Counts() Counts {
	counts := Counts{
		Specialties:   len(batch.Specialties),
		Doctors:       len(batch.Doctors),
		Patients:      len(batch.Patients),
		Diagnoses:     len(batch.Diagnoses),
		Appointments:  len(batch.Appointments),
		Prescriptions: len(batch.Prescriptions),
	}
	for _, appointment := range batch.Appointments {
		if appointment.Status == "completed" {
			counts.Conclusions++
			counts.AppointmentDiagnoses++
		}
	}
	return counts
}

func (counts Counts) OperationalRows() int {
	return counts.Patients + counts.Appointments + counts.AppointmentDiagnoses + counts.Conclusions + counts.Prescriptions
}
