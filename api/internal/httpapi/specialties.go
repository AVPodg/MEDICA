package httpapi

import (
	"net/http"

	"github.com/AVPodg/MEDICA/api/internal/directory"
)

var specialtiesFields = []string{
	"name",
}

func (handler *directoryHandler) listSpecialties(response http.ResponseWriter, request *http.Request) {
	options, invalidField := ReadListOptions(request, directory.SpecialtiesSorts, []string{"search"})
	if invalidField != "" {
		WriteValidationError(response, invalidField)
		return
	}
	page, err := handler.store.ListSpecialties(request.Context(), options)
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
	specialty, err := handler.store.GetSpecialty(request.Context(), id)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, specialty)
}

func (handler *directoryHandler) createSpecialty(response http.ResponseWriter, request *http.Request) {
	var input directory.SpecialtyInput
	if !ReadJSON(response, request, &input, specialtiesFields) {
		return
	}
	if invalidField := input.ValidateCreation(); invalidField != "" {
		WriteValidationError(response, invalidField)
		return
	}
	specialty := input.ApplyTo(directory.Specialty{})
	id, err := handler.store.CreateSpecialty(request.Context(), specialty)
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
	var input directory.SpecialtyInput
	if !ReadJSON(response, request, &input, specialtiesFields) {
		return
	}
	if invalidField := input.ValidateChanges(); invalidField != "" {
		WriteValidationError(response, invalidField)
		return
	}
	specialty, err := handler.store.UpdateSpecialty(request.Context(), id, input)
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
	if err := handler.store.DeleteSpecialty(request.Context(), id); err != nil {
		WriteError(response, err)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}
