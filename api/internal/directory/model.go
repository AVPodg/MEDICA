package directory

import (
	"context"
	"errors"
)

type Page[T any] struct {
	Items  []T `json:"items"`
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type ListOptions struct {
	Limit        int
	Offset       int
	Sort         string
	Search       string
	RecordNumber *string
	Code         *string
	SpecialtyID  *int64
	Active       *bool
}

var (
	ErrDoctorBusy     = errors.New("doctor_busy")
	ErrPatientBusy    = errors.New("patient_busy")
	ErrInactiveDoctor = errors.New("inactive_doctor")
	ErrInvalidStatus  = errors.New("invalid_status")
	ErrInvalidInput   = errors.New("validation_error")
	ErrNotFound       = errors.New("not_found")
	ErrDuplicate      = errors.New("duplicate_record")
	ErrLinked         = errors.New("linked_record")
)

type Store interface {
	ListPatients(context.Context, ListOptions) (Page[Patient], error)
	GetPatient(context.Context, int64) (Patient, error)
	CreatePatient(context.Context, Patient) (int64, error)
	UpdatePatient(context.Context, int64, PatientInput) (Patient, error)
	DeletePatient(context.Context, int64) error

	ListDoctors(context.Context, ListOptions) (Page[Doctor], error)
	GetDoctor(context.Context, int64) (Doctor, error)
	CreateDoctor(context.Context, Doctor) (int64, error)
	UpdateDoctor(context.Context, int64, DoctorInput) (Doctor, error)
	DeleteDoctor(context.Context, int64) error

	ListSpecialties(context.Context, ListOptions) (Page[Specialty], error)
	GetSpecialty(context.Context, int64) (Specialty, error)
	CreateSpecialty(context.Context, Specialty) (int64, error)
	UpdateSpecialty(context.Context, int64, SpecialtyInput) (Specialty, error)
	DeleteSpecialty(context.Context, int64) error

	ListDiagnoses(context.Context, ListOptions) (Page[Diagnosis], error)
	GetDiagnosis(context.Context, int64) (Diagnosis, error)
	CreateDiagnosis(context.Context, Diagnosis) (int64, error)
	UpdateDiagnosis(context.Context, int64, DiagnosisInput) (Diagnosis, error)
	DeleteDiagnosis(context.Context, int64) error
}
