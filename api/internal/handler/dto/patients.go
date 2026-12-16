package dto

import (
	"errors"
	"slices"

	"github.com/AVPodg/MEDICA/api/internal/model"
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

type PatientInput struct {
	RecordNumber *string `json:"recordNumber"`
	FullName     *string `json:"fullName"`
	BirthDate    *string `json:"birthDate"`
	Phone        *string `json:"phone"`
}

func (input PatientInput) Model() (model.PatientInput, error) {
	result := model.PatientInput{RecordNumber: input.RecordNumber, FullName: input.FullName, Phone: input.Phone}
	if input.BirthDate != nil {
		date, err := ParseDate(*input.BirthDate, "birthDate")
		if err != nil {
			return model.PatientInput{}, err
		}
		result.BirthDate = &date
	}
	return result, nil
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
