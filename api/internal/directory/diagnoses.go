package directory

import (
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

type Diagnosis struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type DiagnosisInput struct {
	Code *string `json:"code"`
	Name *string `json:"name"`
}

func (input DiagnosisInput) ValidateCreation() string {
	if input.Code == nil {
		return "code"
	}
	if input.Name == nil {
		return "name"
	}
	return input.ValidateChanges()
}

func (input DiagnosisInput) ValidateChanges() string {
	if input.Code != nil && !validation.ValidRequiredText(*input.Code, 12) {
		return "code"
	}
	if input.Name != nil && !validation.ValidRequiredText(*input.Name, 0) {
		return "name"
	}
	return ""
}

func (input DiagnosisInput) ApplyTo(current Diagnosis) Diagnosis {
	if input.Code != nil {
		current.Code = *input.Code
	}
	if input.Name != nil {
		current.Name = *input.Name
	}
	return current
}

var DiagnosesSorts = map[string]string{
	"id":   "diagnosis_id",
	"code": "code",
	"name": "name",
}
