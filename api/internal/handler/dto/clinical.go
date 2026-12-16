package dto

import (
	"encoding/json"
	"fmt"

	"github.com/AVPodg/MEDICA/api/internal/model"
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

type VisitDiagnosis struct {
	DiagnosisID int64  `json:"diagnosisId"`
	Primary     bool   `json:"primary"`
	Note        string `json:"note"`
}
type Prescription struct {
	Medication   string  `json:"medication"`
	Dose         float64 `json:"dose"`
	Unit         string  `json:"unit"`
	TimesPerDay  int     `json:"timesPerDay"`
	Days         int     `json:"days"`
	Instructions string  `json:"instructions"`
}

func (diagnosis *VisitDiagnosis) UnmarshalJSON(data []byte) error {
	type fields VisitDiagnosis
	if field := validation.DecodeObject(data, (*fields)(diagnosis), []string{"diagnosisId", "primary", "note"}); field != "" {
		return fmt.Errorf("invalid diagnosis: %s", field)
	}
	var required struct {
		Primary *bool `json:"primary"`
	}
	if err := json.Unmarshal(data, &required); err != nil {
		return err
	}
	if required.Primary == nil {
		return fmt.Errorf("primary is required")
	}
	return nil
}

func (prescription *Prescription) UnmarshalJSON(data []byte) error {
	type fields Prescription
	allowed := []string{"medication", "dose", "unit", "timesPerDay", "days", "instructions"}
	if field := validation.DecodeObject(data, (*fields)(prescription), allowed); field != "" {
		return fmt.Errorf("invalid prescription: %s", field)
	}
	return nil
}

type CloseVisitRequest struct {
	Conclusion    string           `json:"conclusion"`
	Diagnoses     []VisitDiagnosis `json:"diagnoses"`
	Prescriptions []Prescription   `json:"prescriptions"`
}

func (input CloseVisitRequest) Model() model.CloseVisitRequest {
	result := model.CloseVisitRequest{Conclusion: input.Conclusion}
	if input.Diagnoses != nil {
		result.Diagnoses = make([]model.VisitDiagnosis, len(input.Diagnoses))
		for index, value := range input.Diagnoses {
			result.Diagnoses[index] = model.VisitDiagnosis(value)
		}
	}
	if input.Prescriptions != nil {
		result.Prescriptions = make([]model.Prescription, len(input.Prescriptions))
		for index, value := range input.Prescriptions {
			result.Prescriptions[index] = model.Prescription(value)
		}
	}
	return result
}
