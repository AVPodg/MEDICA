package directory

import (
	"context"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

type Store interface {
	ListPatients(context.Context, model.ListOptions) (model.Page[Patient], error)
	GetPatient(context.Context, int64) (Patient, error)
	CreatePatient(context.Context, Patient) (int64, error)
	UpdatePatient(context.Context, int64, PatientInput) (Patient, error)
	DeletePatient(context.Context, int64) error

	ListDoctors(context.Context, model.ListOptions) (model.Page[Doctor], error)
	GetDoctor(context.Context, int64) (Doctor, error)
	CreateDoctor(context.Context, Doctor) (int64, error)
	UpdateDoctor(context.Context, int64, DoctorInput) (Doctor, error)
	DeleteDoctor(context.Context, int64) error

	ListSpecialties(context.Context, model.ListOptions) (model.Page[Specialty], error)
	GetSpecialty(context.Context, int64) (Specialty, error)
	CreateSpecialty(context.Context, Specialty) (int64, error)
	UpdateSpecialty(context.Context, int64, SpecialtyInput) (Specialty, error)
	DeleteSpecialty(context.Context, int64) error

	ListDiagnoses(context.Context, model.ListOptions) (model.Page[Diagnosis], error)
	GetDiagnosis(context.Context, int64) (Diagnosis, error)
	CreateDiagnosis(context.Context, Diagnosis) (int64, error)
	UpdateDiagnosis(context.Context, int64, DiagnosisInput) (Diagnosis, error)
	DeleteDiagnosis(context.Context, int64) error
}
