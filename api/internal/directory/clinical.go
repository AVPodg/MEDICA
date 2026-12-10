package directory

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
)

type ClinicalStore interface {
	GetAppointment(context.Context, int64) (Appointment, error)
	ListAppointments(context.Context, AppointmentOptions) (Page[Appointment], error)
	CloseVisit(context.Context, int64, CloseVisitRequest) (Appointment, error)
}

type CloseVisitRequest struct {
	Conclusion    string           `json:"conclusion"`
	Diagnoses     []VisitDiagnosis `json:"diagnoses"`
	Prescriptions []Prescription   `json:"prescriptions"`
}

func (input CloseVisitRequest) validate() string {
	if !validRequiredText(input.Conclusion, 0) {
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
		if diagnosis.DiagnosisID < 1 || diagnosis.DiagnosisID > maximumID {
			return field + ".diagnosisId"
		}
		if seen[diagnosis.DiagnosisID] {
			return field + ".diagnosisId"
		}
		seen[diagnosis.DiagnosisID] = true
		if diagnosis.Primary {
			primaryCount++
		}
		if !validOptionalText(diagnosis.Note, 0) {
			return field + ".note"
		}
	}
	if len(input.Diagnoses) > 0 && primaryCount != 1 {
		return "diagnoses"
	}
	for index, prescription := range input.Prescriptions {
		field := fmt.Sprintf("prescriptions[%d]", index)
		if !validRequiredText(prescription.Medication, 0) {
			return field + ".medication"
		}
		if math.IsNaN(prescription.Dose) || math.IsInf(prescription.Dose, 0) || prescription.Dose < 0.01 || prescription.Dose > 999999.99 {
			return field + ".dose"
		}
		if !validRequiredText(prescription.Unit, 0) {
			return field + ".unit"
		}
		if prescription.TimesPerDay < 1 || prescription.TimesPerDay > 12 {
			return field + ".timesPerDay"
		}
		if prescription.Days < 1 || prescription.Days > 365 {
			return field + ".days"
		}
		if !validOptionalText(prescription.Instructions, 0) {
			return field + ".instructions"
		}
	}
	return ""
}

func (diagnosis *VisitDiagnosis) UnmarshalJSON(data []byte) error {
	type fields VisitDiagnosis
	if field := decodeObject(data, (*fields)(diagnosis), []string{"diagnosisId", "primary", "note"}); field != "" {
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
	if field := decodeObject(data, (*fields)(prescription), allowed); field != "" {
		return fmt.Errorf("invalid prescription: %s", field)
	}
	return nil
}

type ClinicalHandler struct{ store ClinicalStore }

func RegisterClinical(mux *http.ServeMux, store ClinicalStore) {
	handler := &ClinicalHandler{store: store}
	mux.HandleFunc("GET /appointments", withRequest(handler.listAppointments))
	mux.HandleFunc("GET /appointments/{id}", withRequest(handler.getAppointment))
	mux.HandleFunc("POST /appointments/{id}/close", withRequest(handler.closeVisit))
}

func (handler *ClinicalHandler) getAppointment(response http.ResponseWriter, request *http.Request) {
	id, ok := readID(response, request)
	if !ok {
		return
	}
	appointment, err := handler.store.GetAppointment(request.Context(), id)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, appointment)
}

func (handler *ClinicalHandler) closeVisit(response http.ResponseWriter, request *http.Request) {
	id, ok := readID(response, request)
	if !ok {
		return
	}
	var input CloseVisitRequest
	if !readJSON(response, request, &input, []string{"conclusion", "diagnoses", "prescriptions"}) {
		return
	}
	if field := input.validate(); field != "" {
		writeValidationError(response, field)
		return
	}
	appointment, err := handler.store.CloseVisit(request.Context(), id, input)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, appointment)
}

func (handler *ClinicalHandler) listAppointments(response http.ResponseWriter, request *http.Request) {
	options, field := readAppointmentOptions(request)
	if field != "" {
		writeValidationError(response, field)
		return
	}
	page, err := handler.store.ListAppointments(request.Context(), options)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, page)
}
