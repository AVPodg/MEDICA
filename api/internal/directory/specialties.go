package directory

import "net/http"

type Specialty struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type SpecialtyInput struct {
	Name *string `json:"name"`
}

func (input SpecialtyInput) validateCreation() string {
	if input.Name == nil {
		return "name"
	}
	return input.validateChanges()
}

func (input SpecialtyInput) validateChanges() string {
	if input.Name != nil && !validRequiredText(*input.Name, 0) {
		return "name"
	}
	return ""
}

func (input SpecialtyInput) applyTo(current Specialty) Specialty {
	if input.Name != nil {
		current.Name = *input.Name
	}
	return current
}

var specialtiesFields = []string{
	"name",
}
var specialtiesSorts = map[string]string{
	"id":   "specialty_id",
	"name": "name",
}

func (handler *Handler) listSpecialties(response http.ResponseWriter, request *http.Request) {
	options, invalidField := readListOptions(request, specialtiesSorts, []string{"search"})
	if invalidField != "" {
		writeValidationError(response, invalidField)
		return
	}
	page, err := handler.store.ListSpecialties(request.Context(), options)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, page)
}

func (handler *Handler) getSpecialty(response http.ResponseWriter, request *http.Request) {
	id, ok := readID(response, request)
	if !ok {
		return
	}
	specialty, err := handler.store.GetSpecialty(request.Context(), id)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, specialty)
}

func (handler *Handler) createSpecialty(response http.ResponseWriter, request *http.Request) {
	var input SpecialtyInput
	if !readJSON(response, request, &input, specialtiesFields) {
		return
	}
	if invalidField := input.validateCreation(); invalidField != "" {
		writeValidationError(response, invalidField)
		return
	}
	specialty := input.applyTo(Specialty{})
	id, err := handler.store.CreateSpecialty(request.Context(), specialty)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusCreated, createdRecord{ID: id})
}

func (handler *Handler) updateSpecialty(response http.ResponseWriter, request *http.Request) {
	id, ok := readID(response, request)
	if !ok {
		return
	}
	var input SpecialtyInput
	if !readJSON(response, request, &input, specialtiesFields) {
		return
	}
	if invalidField := input.validateChanges(); invalidField != "" {
		writeValidationError(response, invalidField)
		return
	}
	specialty, err := handler.store.UpdateSpecialty(request.Context(), id, input)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, specialty)
}

func (handler *Handler) deleteSpecialty(response http.ResponseWriter, request *http.Request) {
	id, ok := readID(response, request)
	if !ok {
		return
	}
	if err := handler.store.DeleteSpecialty(request.Context(), id); err != nil {
		writeError(response, err)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}
