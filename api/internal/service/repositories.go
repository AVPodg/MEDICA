package service

import (
	"context"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

type PatientRepository interface {
	ListPatients(context.Context, model.ListOptions) (model.Page[model.Patient], error)
	GetPatient(context.Context, int64) (model.Patient, error)
	CreatePatient(context.Context, model.Patient) (int64, error)
	UpdatePatient(context.Context, int64, model.PatientInput) (model.Patient, error)
	DeletePatient(context.Context, int64) error
}

type DoctorRepository interface {
	ListDoctors(context.Context, model.ListOptions) (model.Page[model.Doctor], error)
	GetDoctor(context.Context, int64) (model.Doctor, error)
	CreateDoctor(context.Context, model.Doctor) (int64, error)
	UpdateDoctor(context.Context, int64, model.DoctorInput) (model.Doctor, error)
	DeleteDoctor(context.Context, int64) error
}

type SpecialtyRepository interface {
	ListSpecialties(context.Context, model.ListOptions) (model.Page[model.Specialty], error)
	GetSpecialty(context.Context, int64) (model.Specialty, error)
	CreateSpecialty(context.Context, model.Specialty) (int64, error)
	UpdateSpecialty(context.Context, int64, model.SpecialtyInput) (model.Specialty, error)
	DeleteSpecialty(context.Context, int64) error
}

type DiagnosisRepository interface {
	ListDiagnoses(context.Context, model.ListOptions) (model.Page[model.Diagnosis], error)
	GetDiagnosis(context.Context, int64) (model.Diagnosis, error)
	CreateDiagnosis(context.Context, model.Diagnosis) (int64, error)
	UpdateDiagnosis(context.Context, int64, model.DiagnosisInput) (model.Diagnosis, error)
	DeleteDiagnosis(context.Context, int64) error
}

type BookingRepository interface {
	Book(context.Context, model.BookingRequest) (int64, error)
	RegisterAndBook(context.Context, model.RegistrationRequest) (model.RegisteredAppointment, error)
	Reschedule(context.Context, int64, model.RescheduleRequest) (model.Appointment, error)
	Cancel(context.Context, int64) (model.Appointment, error)
}

type ClinicalRepository interface {
	GetAppointment(context.Context, int64) (model.Appointment, error)
	ListAppointments(context.Context, model.AppointmentOptions) (model.Page[model.Appointment], error)
	CloseVisit(context.Context, int64, model.CloseVisitRequest) (model.Appointment, error)
}

type ReportRepository interface {
	QueryReport(context.Context, model.ReportRequest) (model.Report, error)
}
