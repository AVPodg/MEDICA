package directory

import (
	"errors"
	"slices"

	"github.com/AVPodg/MEDICA/api/internal/validation"
)

type Patient struct {
	ID           int64  `json:"id"`
	RecordNumber string `json:"recordNumber"`
	FullName     string `json:"fullName"`
	BirthDate    string `json:"birthDate"`
	Phone        string `json:"phone"`
}

type PatientInput struct {
	RecordNumber *string `json:"recordNumber"`
	FullName     *string `json:"fullName"`
	BirthDate    *string `json:"birthDate"`
	Phone        *string `json:"phone"`
}

func (input PatientInput) ValidateCreation() string {
	if input.RecordNumber == nil {
		return "recordNumber"
	}
	if input.FullName == nil {
		return "fullName"
	}
	if input.BirthDate == nil {
		return "birthDate"
	}
	return input.ValidateChanges()
}

func (input PatientInput) ValidateChanges() string {
	if input.RecordNumber != nil && !validation.ValidRequiredText(*input.RecordNumber, 20) {
		return "recordNumber"
	}
	if input.FullName != nil && !validation.ValidRequiredText(*input.FullName, 0) {
		return "fullName"
	}
	if input.BirthDate != nil && !validation.ValidBirthDate(*input.BirthDate) {
		return "birthDate"
	}
	if input.Phone != nil && !validation.ValidOptionalText(*input.Phone, 20) {
		return "phone"
	}
	return ""
}

func (input PatientInput) ApplyTo(current Patient) Patient {
	if input.RecordNumber != nil {
		current.RecordNumber = *input.RecordNumber
	}
	if input.FullName != nil {
		current.FullName = *input.FullName
	}
	if input.BirthDate != nil {
		current.BirthDate = *input.BirthDate
	}
	if input.Phone != nil {
		current.Phone = *input.Phone
	}
	return current
}

var PatientsSorts = map[string]string{
	"id":           "patient_id",
	"recordNumber": "medical_record_number",
	"fullName":     "full_name",
}

var patientsFields = []string{
	"recordNumber",
	"fullName",
	"birthDate",
	"phone",
}

func (input *PatientInput) UnmarshalJSON(data []byte) error {
	type patientFields PatientInput
	if field := validation.DecodeObject(data, (*patientFields)(input), patientsFields); field != "" {
		return errors.New("invalid patient field: " + field)
	}
	return nil
}

func PatientFields() []string {
	return slices.Clone(patientsFields)
}
