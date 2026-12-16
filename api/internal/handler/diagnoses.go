package handler

import (
	"net/http"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

var diagnosesFields = []string{
	"code",
	"name",
}

func (handler *directoryHandler) listDiagnoses(response http.ResponseWriter, request *http.Request) {
	options, invalidField := ReadListOptions(request, []string{"id", "code", "name"}, []string{"code", "search"})
	if invalidField != "" {
		WriteValidationError(response, invalidField)
		return
	}
	page, err := handler.service.ListDiagnoses(request.Context(), options)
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
	diagnosis, err := handler.service.GetDiagnosis(request.Context(), id)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, diagnosis)
}

func (handler *directoryHandler) createDiagnosis(response http.ResponseWriter, request *http.Request) {
	var input model.DiagnosisInput
	if !ReadJSON(response, request, &input, diagnosesFields) {
		return
	}
	id, err := handler.service.CreateDiagnosis(request.Context(), input)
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
	var input model.DiagnosisInput
	if !ReadJSON(response, request, &input, diagnosesFields) {
		return
	}
	diagnosis, err := handler.service.UpdateDiagnosis(request.Context(), id, input)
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
	if err := handler.service.DeleteDiagnosis(request.Context(), id); err != nil {
		WriteError(response, err)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}
