package handler

import (
	"net/http"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

var specialtiesFields = []string{
	"name",
}

func (handler *directoryHandler) listSpecialties(response http.ResponseWriter, request *http.Request) {
	options, invalidField := ReadListOptions(request, []string{"id", "name"}, []string{"search"})
	if invalidField != "" {
		WriteValidationError(response, invalidField)
		return
	}
	page, err := handler.service.ListSpecialties(request.Context(), options)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, page)
}

func (handler *directoryHandler) getSpecialty(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	specialty, err := handler.service.GetSpecialty(request.Context(), id)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, specialty)
}

func (handler *directoryHandler) createSpecialty(response http.ResponseWriter, request *http.Request) {
	var input model.SpecialtyInput
	if !ReadJSON(response, request, &input, specialtiesFields) {
		return
	}
	id, err := handler.service.CreateSpecialty(request.Context(), input)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusCreated, CreatedRecord{ID: id})
}

func (handler *directoryHandler) updateSpecialty(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	var input model.SpecialtyInput
	if !ReadJSON(response, request, &input, specialtiesFields) {
		return
	}
	specialty, err := handler.service.UpdateSpecialty(request.Context(), id, input)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, specialty)
}

func (handler *directoryHandler) deleteSpecialty(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	if err := handler.service.DeleteSpecialty(request.Context(), id); err != nil {
		WriteError(response, err)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}
