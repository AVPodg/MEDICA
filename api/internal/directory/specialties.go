package directory

import (
	"net/http"

	"github.com/AVPodg/MEDICA/api/internal/httpapi"
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

type Specialty struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type SpecialtyInput struct {
	Name *string `json:"name"`
}

func (input SpecialtyInput) ValidateCreation() string {
	if input.Name == nil {
		return "name"
	}
	return input.validateChanges()
}

func (input SpecialtyInput) validateChanges() string {
	if input.Name != nil && !validation.ValidRequiredText(*input.Name, 0) {
		return "name"
	}
	return ""
}

func (input SpecialtyInput) ApplyTo(current Specialty) Specialty {
	if input.Name != nil {
		current.Name = *input.Name
	}
	return current
}

var specialtiesFields = []string{
	"name",
}
var SpecialtiesSorts = map[string]string{
	"id":   "specialty_id",
	"name": "name",
}

func (handler *Handler) listSpecialties(response http.ResponseWriter, request *http.Request) {
	options, invalidField := httpapi.ReadListOptions(request, SpecialtiesSorts, []string{"search"})
	if invalidField != "" {
		httpapi.WriteValidationError(response, invalidField)
		return
	}
	page, err := handler.store.ListSpecialties(request.Context(), options)
	if err != nil {
		httpapi.WriteError(response, err)
		return
	}
	httpapi.WriteJSON(response, http.StatusOK, page)
}

func (handler *Handler) getSpecialty(response http.ResponseWriter, request *http.Request) {
	id, ok := httpapi.ReadID(response, request)
	if !ok {
		return
	}
	specialty, err := handler.store.GetSpecialty(request.Context(), id)
	if err != nil {
		httpapi.WriteError(response, err)
		return
	}
	httpapi.WriteJSON(response, http.StatusOK, specialty)
}

func (handler *Handler) createSpecialty(response http.ResponseWriter, request *http.Request) {
	var input SpecialtyInput
	if !httpapi.ReadJSON(response, request, &input, specialtiesFields) {
		return
	}
	if invalidField := input.ValidateCreation(); invalidField != "" {
		httpapi.WriteValidationError(response, invalidField)
		return
	}
	specialty := input.ApplyTo(Specialty{})
	id, err := handler.store.CreateSpecialty(request.Context(), specialty)
	if err != nil {
		httpapi.WriteError(response, err)
		return
	}
	httpapi.WriteJSON(response, http.StatusCreated, httpapi.CreatedRecord{ID: id})
}

func (handler *Handler) updateSpecialty(response http.ResponseWriter, request *http.Request) {
	id, ok := httpapi.ReadID(response, request)
	if !ok {
		return
	}
	var input SpecialtyInput
	if !httpapi.ReadJSON(response, request, &input, specialtiesFields) {
		return
	}
	if invalidField := input.validateChanges(); invalidField != "" {
		httpapi.WriteValidationError(response, invalidField)
		return
	}
	specialty, err := handler.store.UpdateSpecialty(request.Context(), id, input)
	if err != nil {
		httpapi.WriteError(response, err)
		return
	}
	httpapi.WriteJSON(response, http.StatusOK, specialty)
}

func (handler *Handler) deleteSpecialty(response http.ResponseWriter, request *http.Request) {
	id, ok := httpapi.ReadID(response, request)
	if !ok {
		return
	}
	if err := handler.store.DeleteSpecialty(request.Context(), id); err != nil {
		httpapi.WriteError(response, err)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}
