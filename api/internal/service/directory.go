package service

import (
	"context"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

type Directory struct {
	Patients    PatientRepository
	Doctors     DoctorRepository
	Specialties SpecialtyRepository
	Diagnoses   DiagnosisRepository
}

func (service *Directory) ListPatients(ctx context.Context, options model.ListOptions) (model.Page[model.Patient], error) {
	if field := options.Validate(); field != "" {
		return model.Page[model.Patient]{}, &model.ValidationError{Field: field}
	}
	return service.Patients.ListPatients(ctx, options)
}

func (service *Directory) GetPatient(ctx context.Context, id int64) (model.Patient, error) {
	if field := model.ValidateID(id, "id"); field != "" {
		return model.Patient{}, &model.ValidationError{Field: field}
	}
	return service.Patients.GetPatient(ctx, id)
}

func (service *Directory) CreatePatient(ctx context.Context, input model.PatientInput) (int64, error) {
	if field := input.ValidateCreation(); field != "" {
		return 0, &model.ValidationError{Field: field}
	}
	patient := input.ApplyTo(model.Patient{})
	return service.Patients.CreatePatient(ctx, patient)
}

func (service *Directory) UpdatePatient(ctx context.Context, id int64, input model.PatientInput) (model.Patient, error) {
	if field := model.ValidateID(id, "id"); field != "" {
		return model.Patient{}, &model.ValidationError{Field: field}
	}
	if field := input.ValidateChanges(); field != "" {
		return model.Patient{}, &model.ValidationError{Field: field}
	}
	return service.Patients.UpdatePatient(ctx, id, input)
}

func (service *Directory) DeletePatient(ctx context.Context, id int64) error {
	if field := model.ValidateID(id, "id"); field != "" {
		return &model.ValidationError{Field: field}
	}
	return service.Patients.DeletePatient(ctx, id)
}

func (service *Directory) ListDoctors(ctx context.Context, options model.ListOptions) (model.Page[model.Doctor], error) {
	if field := options.Validate(); field != "" {
		return model.Page[model.Doctor]{}, &model.ValidationError{Field: field}
	}
	return service.Doctors.ListDoctors(ctx, options)
}

func (service *Directory) GetDoctor(ctx context.Context, id int64) (model.Doctor, error) {
	if field := model.ValidateID(id, "id"); field != "" {
		return model.Doctor{}, &model.ValidationError{Field: field}
	}
	return service.Doctors.GetDoctor(ctx, id)
}

func (service *Directory) CreateDoctor(ctx context.Context, input model.DoctorInput) (int64, error) {
	if field := input.ValidateCreation(); field != "" {
		return 0, &model.ValidationError{Field: field}
	}
	doctor := input.ApplyTo(model.Doctor{Active: true})
	return service.Doctors.CreateDoctor(ctx, doctor)
}

func (service *Directory) UpdateDoctor(ctx context.Context, id int64, input model.DoctorInput) (model.Doctor, error) {
	if field := model.ValidateID(id, "id"); field != "" {
		return model.Doctor{}, &model.ValidationError{Field: field}
	}
	if field := input.ValidateChanges(); field != "" {
		return model.Doctor{}, &model.ValidationError{Field: field}
	}
	return service.Doctors.UpdateDoctor(ctx, id, input)
}

func (service *Directory) DeleteDoctor(ctx context.Context, id int64) error {
	if field := model.ValidateID(id, "id"); field != "" {
		return &model.ValidationError{Field: field}
	}
	return service.Doctors.DeleteDoctor(ctx, id)
}

func (service *Directory) ListSpecialties(ctx context.Context, options model.ListOptions) (model.Page[model.Specialty], error) {
	if field := options.Validate(); field != "" {
		return model.Page[model.Specialty]{}, &model.ValidationError{Field: field}
	}
	return service.Specialties.ListSpecialties(ctx, options)
}

func (service *Directory) GetSpecialty(ctx context.Context, id int64) (model.Specialty, error) {
	if field := model.ValidateID(id, "id"); field != "" {
		return model.Specialty{}, &model.ValidationError{Field: field}
	}
	return service.Specialties.GetSpecialty(ctx, id)
}

func (service *Directory) CreateSpecialty(ctx context.Context, input model.SpecialtyInput) (int64, error) {
	if field := input.ValidateCreation(); field != "" {
		return 0, &model.ValidationError{Field: field}
	}
	specialty := input.ApplyTo(model.Specialty{})
	return service.Specialties.CreateSpecialty(ctx, specialty)
}

func (service *Directory) UpdateSpecialty(ctx context.Context, id int64, input model.SpecialtyInput) (model.Specialty, error) {
	if field := model.ValidateID(id, "id"); field != "" {
		return model.Specialty{}, &model.ValidationError{Field: field}
	}
	if field := input.ValidateChanges(); field != "" {
		return model.Specialty{}, &model.ValidationError{Field: field}
	}
	return service.Specialties.UpdateSpecialty(ctx, id, input)
}

func (service *Directory) DeleteSpecialty(ctx context.Context, id int64) error {
	if field := model.ValidateID(id, "id"); field != "" {
		return &model.ValidationError{Field: field}
	}
	return service.Specialties.DeleteSpecialty(ctx, id)
}

func (service *Directory) ListDiagnoses(ctx context.Context, options model.ListOptions) (model.Page[model.Diagnosis], error) {
	if field := options.Validate(); field != "" {
		return model.Page[model.Diagnosis]{}, &model.ValidationError{Field: field}
	}
	return service.Diagnoses.ListDiagnoses(ctx, options)
}

func (service *Directory) GetDiagnosis(ctx context.Context, id int64) (model.Diagnosis, error) {
	if field := model.ValidateID(id, "id"); field != "" {
		return model.Diagnosis{}, &model.ValidationError{Field: field}
	}
	return service.Diagnoses.GetDiagnosis(ctx, id)
}

func (service *Directory) CreateDiagnosis(ctx context.Context, input model.DiagnosisInput) (int64, error) {
	if field := input.ValidateCreation(); field != "" {
		return 0, &model.ValidationError{Field: field}
	}
	diagnosis := input.ApplyTo(model.Diagnosis{})
	return service.Diagnoses.CreateDiagnosis(ctx, diagnosis)
}

func (service *Directory) UpdateDiagnosis(ctx context.Context, id int64, input model.DiagnosisInput) (model.Diagnosis, error) {
	if field := model.ValidateID(id, "id"); field != "" {
		return model.Diagnosis{}, &model.ValidationError{Field: field}
	}
	if field := input.ValidateChanges(); field != "" {
		return model.Diagnosis{}, &model.ValidationError{Field: field}
	}
	return service.Diagnoses.UpdateDiagnosis(ctx, id, input)
}

func (service *Directory) DeleteDiagnosis(ctx context.Context, id int64) error {
	if field := model.ValidateID(id, "id"); field != "" {
		return &model.ValidationError{Field: field}
	}
	return service.Diagnoses.DeleteDiagnosis(ctx, id)
}
