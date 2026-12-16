package httpapi

import (
	"net/http"

	"github.com/AVPodg/MEDICA/api/internal/directory"
)

var diagnosesFields = []string{
	"code",
	"name",
}

func (handler *directoryHandler) listDiagnoses(response http.ResponseWriter, request *http.Request) {
	options, invalidField := ReadListOptions(request, directory.DiagnosesSorts, []string{"code", "search"})
	if invalidField != "" {
		WriteValidationError(response, invalidField)
		return
	}
	page, err := handler.store.ListDiagnoses(request.Context(), options)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, page)
}

func (handler *directoryHandler) getDiagnosis(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	diagnosis, err := handler.store.GetDiagnosis(request.Context(), id)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, diagnosis)
}

func (handler *directoryHandler) createDiagnosis(response http.ResponseWriter, request *http.Request) {
	var input directory.DiagnosisInput
	if !ReadJSON(response, request, &input, diagnosesFields) {
		return
	}
	if invalidField := input.ValidateCreation(); invalidField != "" {
		WriteValidationError(response, invalidField)
		return
	}
	diagnosis := input.ApplyTo(directory.Diagnosis{})
	id, err := handler.store.CreateDiagnosis(request.Context(), diagnosis)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusCreated, CreatedRecord{ID: id})
}

func (handler *directoryHandler) updateDiagnosis(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	var input directory.DiagnosisInput
	if !ReadJSON(response, request, &input, diagnosesFields) {
		return
	}
	if invalidField := input.ValidateChanges(); invalidField != "" {
		WriteValidationError(response, invalidField)
		return
	}
	diagnosis, err := handler.store.UpdateDiagnosis(request.Context(), id, input)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, diagnosis)
}

func (handler *directoryHandler) deleteDiagnosis(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	if err := handler.store.DeleteDiagnosis(request.Context(), id); err != nil {
		WriteError(response, err)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}
