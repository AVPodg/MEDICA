package directory

import (
	"errors"
	"net/http"

	"github.com/AVPodg/MEDICA/api/internal/httpapi"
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
	return input.validateChanges()
}

func (input PatientInput) validateChanges() string {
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

var patientsFields = []string{
	"recordNumber",
	"fullName",
	"birthDate",
	"phone",
}
var PatientsSorts = map[string]string{
	"id":           "patient_id",
	"recordNumber": "medical_record_number",
	"fullName":     "full_name",
}

func (handler *Handler) listPatients(response http.ResponseWriter, request *http.Request) {
	options, invalidField := httpapi.ReadListOptions(request, PatientsSorts, []string{"recordNumber", "search"})
	if invalidField != "" {
		httpapi.WriteValidationError(response, invalidField)
		return
	}
	page, err := handler.store.ListPatients(request.Context(), options)
	if err != nil {
		httpapi.WriteError(response, err)
		return
	}
	httpapi.WriteJSON(response, http.StatusOK, page)
}

func (handler *Handler) getPatient(response http.ResponseWriter, request *http.Request) {
	id, ok := httpapi.ReadID(response, request)
	if !ok {
		return
	}
	patient, err := handler.store.GetPatient(request.Context(), id)
	if err != nil {
		httpapi.WriteError(response, err)
		return
	}
	httpapi.WriteJSON(response, http.StatusOK, patient)
}

func (handler *Handler) createPatient(response http.ResponseWriter, request *http.Request) {
	var input PatientInput
	if !httpapi.ReadJSON(response, request, &input, patientsFields) {
		return
	}
	if invalidField := input.ValidateCreation(); invalidField != "" {
		httpapi.WriteValidationError(response, invalidField)
		return
	}
	patient := input.ApplyTo(Patient{})
	id, err := handler.store.CreatePatient(request.Context(), patient)
	if err != nil {
		httpapi.WriteError(response, err)
		return
	}
	httpapi.WriteJSON(response, http.StatusCreated, httpapi.CreatedRecord{ID: id})
}

func (handler *Handler) updatePatient(response http.ResponseWriter, request *http.Request) {
	id, ok := httpapi.ReadID(response, request)
	if !ok {
		return
	}
	var input PatientInput
	if !httpapi.ReadJSON(response, request, &input, patientsFields) {
		return
	}
	if invalidField := input.validateChanges(); invalidField != "" {
		httpapi.WriteValidationError(response, invalidField)
		return
	}
	patient, err := handler.store.UpdatePatient(request.Context(), id, input)
	if err != nil {
		httpapi.WriteError(response, err)
		return
	}
	httpapi.WriteJSON(response, http.StatusOK, patient)
}

func (handler *Handler) deletePatient(response http.ResponseWriter, request *http.Request) {
	id, ok := httpapi.ReadID(response, request)
	if !ok {
		return
	}
	if err := handler.store.DeletePatient(request.Context(), id); err != nil {
		httpapi.WriteError(response, err)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}

func (input *PatientInput) UnmarshalJSON(data []byte) error {
	type patientFields PatientInput
	if field := httpapi.DecodeObject(data, (*patientFields)(input), patientsFields); field != "" {
		return errors.New("invalid patient field: " + field)
	}
	return nil
}
