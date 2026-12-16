package directory

import (
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

type Doctor struct {
	ID            int64  `json:"id"`
	FullName      string `json:"fullName"`
	LicenseNumber string `json:"licenseNumber"`
	SpecialtyID   int64  `json:"specialtyId"`
	Active        bool   `json:"active"`
}

type DoctorInput struct {
	FullName      *string `json:"fullName"`
	LicenseNumber *string `json:"licenseNumber"`
	SpecialtyID   *int64  `json:"specialtyId"`
	Active        *bool   `json:"active"`
}

func (input DoctorInput) ValidateCreation() string {
	if input.FullName == nil {
		return "fullName"
	}
	if input.LicenseNumber == nil {
		return "licenseNumber"
	}
	if input.SpecialtyID == nil {
		return "specialtyId"
	}
	return input.ValidateChanges()
}

func (input DoctorInput) ValidateChanges() string {
	if input.FullName != nil && !validation.ValidRequiredText(*input.FullName, 0) {
		return "fullName"
	}
	if input.LicenseNumber != nil && !validation.ValidRequiredText(*input.LicenseNumber, 30) {
		return "licenseNumber"
	}
	if input.SpecialtyID != nil && (*input.SpecialtyID < 1 || *input.SpecialtyID > validation.MaximumID) {
		return "specialtyId"
	}
	return ""
}

func (input DoctorInput) ApplyTo(current Doctor) Doctor {
	if input.FullName != nil {
		current.FullName = *input.FullName
	}
	if input.LicenseNumber != nil {
		current.LicenseNumber = *input.LicenseNumber
	}
	if input.SpecialtyID != nil {
		current.SpecialtyID = *input.SpecialtyID
	}
	if input.Active != nil {
		current.Active = *input.Active
	}
	return current
}

var DoctorsSorts = map[string]string{
	"id":            "doctor_id",
	"fullName":      "full_name",
	"licenseNumber": "license_number",
}
