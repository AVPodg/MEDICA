package directory

import (
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

type Specialty struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type SpecialtyInput struct {
	Name *string `json:"name"`
}

func (input SpecialtyInput) ValidateCreation() string {
	if input.Name == nil {
		return "name"
	}
	return input.ValidateChanges()
}

func (input SpecialtyInput) ValidateChanges() string {
	if input.Name != nil && !validation.ValidRequiredText(*input.Name, 0) {
		return "name"
	}
	return ""
}

func (input SpecialtyInput) ApplyTo(current Specialty) Specialty {
	if input.Name != nil {
		current.Name = *input.Name
	}
	return current
}

var SpecialtiesSorts = map[string]string{
	"id":   "specialty_id",
	"name": "name",
}
