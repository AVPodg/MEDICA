package model

import (
	"fmt"

	"github.com/AVPodg/MEDICA/api/internal/validation"
)

type CloseVisitRequest struct {
	Conclusion    string           `json:"conclusion"`
	Diagnoses     []VisitDiagnosis `json:"diagnoses"`
	Prescriptions []Prescription   `json:"prescriptions"`
}

func (input CloseVisitRequest) Validate() string {
	if !validation.ValidRequiredText(input.Conclusion, 0) {
		return "conclusion"
	}
	if input.Diagnoses == nil {
		return "diagnoses"
	}
	if input.Prescriptions == nil {
		return "prescriptions"
	}
	seen := map[int64]bool{}
	primaryCount := 0
	for index, diagnosis := range input.Diagnoses {
		field := fmt.Sprintf("diagnoses[%d]", index)
		if diagnosis.DiagnosisID < 1 || diagnosis.DiagnosisID > validation.MaximumID {
			return field + ".diagnosisId"
		}
		if seen[diagnosis.DiagnosisID] {
			return field + ".diagnosisId"
		}
		seen[diagnosis.DiagnosisID] = true
		if diagnosis.Primary {
			primaryCount++
		}
		if !validation.ValidOptionalText(diagnosis.Note, 0) {
			return field + ".note"
		}
	}
	if len(input.Diagnoses) > 0 && primaryCount != 1 {
		return "diagnoses"
	}
	for index, prescription := range input.Prescriptions {
		field := fmt.Sprintf("prescriptions[%d]", index)
		if !validation.ValidRequiredText(prescription.Medication, 0) {
			return field + ".medication"
		}
		if !validation.ValidDose(prescription.Dose) {
			return field + ".dose"
		}
		if !validation.ValidRequiredText(prescription.Unit, 0) {
			return field + ".unit"
		}
		if prescription.TimesPerDay < MinimumTimesPerDay || prescription.TimesPerDay > MaximumTimesPerDay {
			return field + ".timesPerDay"
		}
		if prescription.Days < MinimumPrescriptionDays || prescription.Days > MaximumPrescriptionDays {
			return field + ".days"
		}
		if !validation.ValidOptionalText(prescription.Instructions, 0) {
			return field + ".instructions"
		}
	}
	return ""
}
