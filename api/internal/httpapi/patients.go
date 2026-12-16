package httpapi

import (
	"net/http"

	"github.com/AVPodg/MEDICA/api/internal/directory"
)

func (handler *directoryHandler) listPatients(response http.ResponseWriter, request *http.Request) {
	options, invalidField := ReadListOptions(request, directory.PatientsSorts, []string{"recordNumber", "search"})
	if invalidField != "" {
		WriteValidationError(response, invalidField)
		return
	}
	page, err := handler.store.ListPatients(request.Context(), options)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, page)
}

func (handler *directoryHandler) getPatient(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	patient, err := handler.store.GetPatient(request.Context(), id)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, patient)
}

func (handler *directoryHandler) createPatient(response http.ResponseWriter, request *http.Request) {
	var input directory.PatientInput
	if !ReadJSON(response, request, &input, directory.PatientFields()) {
		return
	}
	if invalidField := input.ValidateCreation(); invalidField != "" {
		WriteValidationError(response, invalidField)
		return
	}
	patient := input.ApplyTo(directory.Patient{})
	id, err := handler.store.CreatePatient(request.Context(), patient)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusCreated, CreatedRecord{ID: id})
}

func (handler *directoryHandler) updatePatient(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	var input directory.PatientInput
	if !ReadJSON(response, request, &input, directory.PatientFields()) {
		return
	}
	if invalidField := input.ValidateChanges(); invalidField != "" {
		WriteValidationError(response, invalidField)
		return
	}
	patient, err := handler.store.UpdatePatient(request.Context(), id, input)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, patient)
}

func (handler *directoryHandler) deletePatient(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	if err := handler.store.DeletePatient(request.Context(), id); err != nil {
		WriteError(response, err)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}
