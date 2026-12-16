package appointments

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/AVPodg/MEDICA/api/internal/httpapi"
	"github.com/AVPodg/MEDICA/api/internal/model"
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

type ClinicalStore interface {
	GetAppointment(context.Context, int64) (Appointment, error)
	ListAppointments(context.Context, AppointmentOptions) (model.Page[Appointment], error)
	CloseVisit(context.Context, int64, CloseVisitRequest) (Appointment, error)
}

type CloseVisitRequest struct {
	Conclusion    string           `json:"conclusion"`
	Diagnoses     []VisitDiagnosis `json:"diagnoses"`
	Prescriptions []Prescription   `json:"prescriptions"`
}

func (input CloseVisitRequest) validate() string {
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
		if prescription.TimesPerDay < 1 || prescription.TimesPerDay > 12 {
			return field + ".timesPerDay"
		}
		if prescription.Days < 1 || prescription.Days > 365 {
			return field + ".days"
		}
		if !validation.ValidOptionalText(prescription.Instructions, 0) {
			return field + ".instructions"
		}
	}
	return ""
}

func (diagnosis *VisitDiagnosis) UnmarshalJSON(data []byte) error {
	type fields VisitDiagnosis
	if field := httpapi.DecodeObject(data, (*fields)(diagnosis), []string{"diagnosisId", "primary", "note"}); field != "" {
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
	if field := httpapi.DecodeObject(data, (*fields)(prescription), allowed); field != "" {
		return fmt.Errorf("invalid prescription: %s", field)
	}
	return nil
}

type ClinicalHandler struct{ store ClinicalStore }

func RegisterClinical(mux *http.ServeMux, store ClinicalStore) {
	handler := &ClinicalHandler{store: store}
	mux.HandleFunc("GET /appointments", httpapi.WithRequest(handler.listAppointments))
	mux.HandleFunc("GET /appointments/{id}", httpapi.WithRequest(handler.getAppointment))
	mux.HandleFunc("POST /appointments/{id}/close", httpapi.WithRequest(handler.closeVisit))
}

func (handler *ClinicalHandler) getAppointment(response http.ResponseWriter, request *http.Request) {
	id, ok := httpapi.ReadID(response, request)
	if !ok {
		return
	}
	appointment, err := handler.store.GetAppointment(request.Context(), id)
	if err != nil {
		httpapi.WriteError(response, err)
		return
	}
	httpapi.WriteJSON(response, http.StatusOK, appointment)
}

func (handler *ClinicalHandler) closeVisit(response http.ResponseWriter, request *http.Request) {
	id, ok := httpapi.ReadID(response, request)
	if !ok {
		return
	}
	var input CloseVisitRequest
	if !httpapi.ReadJSON(response, request, &input, []string{"conclusion", "diagnoses", "prescriptions"}) {
		return
	}
	if field := input.validate(); field != "" {
		httpapi.WriteValidationError(response, field)
		return
	}
	appointment, err := handler.store.CloseVisit(request.Context(), id, input)
	if err != nil {
		httpapi.WriteError(response, err)
		return
	}
	httpapi.WriteJSON(response, http.StatusOK, appointment)
}

func (handler *ClinicalHandler) listAppointments(response http.ResponseWriter, request *http.Request) {
	options, field := readAppointmentOptions(request)
	if field != "" {
		httpapi.WriteValidationError(response, field)
		return
	}
	page, err := handler.store.ListAppointments(request.Context(), options)
	if err != nil {
		httpapi.WriteError(response, err)
		return
	}
	httpapi.WriteJSON(response, http.StatusOK, page)
}
