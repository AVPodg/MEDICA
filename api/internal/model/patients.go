package model

import (
	"time"

	"github.com/AVPodg/MEDICA/api/internal/validation"
)

type Patient struct {
	ID           int64  `json:"id"`
	RecordNumber string `json:"recordNumber"`
	FullName     string `json:"fullName"`
	BirthDate    Date   `json:"birthDate"`
	Phone        string `json:"phone"`
}

type PatientInput struct {
	RecordNumber *string `json:"recordNumber"`
	FullName     *string `json:"fullName"`
	BirthDate    *Date   `json:"birthDate"`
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
	if input.RecordNumber != nil && !validation.ValidRequiredText(*input.RecordNumber, MaximumRecordNumberLength) {
		return "recordNumber"
	}
	if input.FullName != nil && !validation.ValidRequiredText(*input.FullName, 0) {
		return "fullName"
	}
	if input.BirthDate != nil && (!input.BirthDate.Valid() || input.BirthDate.After(DateFromTime(time.Now().In(validation.Moscow)))) {
		return "birthDate"
	}
	if input.Phone != nil && !validation.ValidOptionalText(*input.Phone, MaximumPhoneLength) {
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
