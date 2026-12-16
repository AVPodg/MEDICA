package service

import (
	"context"
	"testing"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

type doctorRepository struct {
	DoctorRepository
	created model.Doctor
}

func (repository *doctorRepository) CreateDoctor(_ context.Context, doctor model.Doctor) (int64, error) {
	repository.created = doctor
	return 7, nil
}

func TestCreateDoctorPreservesDefaultAndExplicitActiveState(t *testing.T) {
	name, license, specialty := "Doctor", "D1", int64(1)
	inactive := false
	for _, test := range []struct {
		name     string
		active   *bool
		expected bool
	}{
		{name: "default", expected: true},
		{name: "explicit inactive", active: &inactive, expected: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			repository := &doctorRepository{}
			id, err := (&Directory{Doctors: repository}).CreateDoctor(context.Background(), model.DoctorInput{
				FullName: &name, LicenseNumber: &license, SpecialtyID: &specialty, Active: test.active,
			})
			if err != nil || id != 7 || repository.created.Active != test.expected {
				t.Fatalf("unexpected creation result id=%d active=%v error=%v", id, repository.created.Active, err)
			}
		})
	}
}
