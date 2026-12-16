package handler

import (
	"net/http"

	"github.com/AVPodg/MEDICA/api/internal/handler/dto"
)

func (handler *directoryHandler) listPatients(response http.ResponseWriter, request *http.Request) {
	options, invalidField := ReadListOptions(request, []string{"id", "recordNumber", "fullName"}, []string{"recordNumber", "search"})
	if invalidField != "" {
		WriteValidationError(response, invalidField)
		return
	}
	page, err := handler.service.ListPatients(request.Context(), options)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, dto.PatientPage(page))
}

func (handler *directoryHandler) getPatient(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	patient, err := handler.service.GetPatient(request.Context(), id)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, dto.PatientResponse(patient))
}

func (handler *directoryHandler) createPatient(response http.ResponseWriter, request *http.Request) {
	var input dto.PatientInput
	if !ReadJSON(response, request, &input, dto.PatientFields()) {
		return
	}
	command, err := input.Model()
	if err != nil {
		WriteError(response, err)
		return
	}
	id, err := handler.service.CreatePatient(request.Context(), command)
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
	var input dto.PatientInput
	if !ReadJSON(response, request, &input, dto.PatientFields()) {
		return
	}
	command, err := input.Model()
	if err != nil {
		WriteError(response, err)
		return
	}
	patient, err := handler.service.UpdatePatient(request.Context(), id, command)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, dto.PatientResponse(patient))
}

func (handler *directoryHandler) deletePatient(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	if err := handler.service.DeletePatient(request.Context(), id); err != nil {
		WriteError(response, err)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}
