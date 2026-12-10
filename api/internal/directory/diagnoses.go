package directory

import "net/http"

type Diagnosis struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type DiagnosisInput struct {
	Code *string `json:"code"`
	Name *string `json:"name"`
}

func (input DiagnosisInput) validateCreation() string {
	if input.Code == nil {
		return "code"
	}
	if input.Name == nil {
		return "name"
	}
	return input.validateChanges()
}

func (input DiagnosisInput) validateChanges() string {
	if input.Code != nil && !validRequiredText(*input.Code, 12) {
		return "code"
	}
	if input.Name != nil && !validRequiredText(*input.Name, 0) {
		return "name"
	}
	return ""
}

func (input DiagnosisInput) applyTo(current Diagnosis) Diagnosis {
	if input.Code != nil {
		current.Code = *input.Code
	}
	if input.Name != nil {
		current.Name = *input.Name
	}
	return current
}

var diagnosesFields = []string{
	"code",
	"name",
}
var diagnosesSorts = map[string]string{
	"id":   "diagnosis_id",
	"code": "code",
	"name": "name",
}

func (handler *Handler) listDiagnoses(response http.ResponseWriter, request *http.Request) {
	options, invalidField := readListOptions(request, diagnosesSorts, []string{"code", "search"})
	if invalidField != "" {
		writeValidationError(response, invalidField)
		return
	}
	page, err := handler.store.ListDiagnoses(request.Context(), options)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, page)
}

func (handler *Handler) getDiagnosis(response http.ResponseWriter, request *http.Request) {
	id, ok := readID(response, request)
	if !ok {
		return
	}
	diagnosis, err := handler.store.GetDiagnosis(request.Context(), id)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, diagnosis)
}

func (handler *Handler) createDiagnosis(response http.ResponseWriter, request *http.Request) {
	var input DiagnosisInput
	if !readJSON(response, request, &input, diagnosesFields) {
		return
	}
	if invalidField := input.validateCreation(); invalidField != "" {
		writeValidationError(response, invalidField)
		return
	}
	diagnosis := input.applyTo(Diagnosis{})
	id, err := handler.store.CreateDiagnosis(request.Context(), diagnosis)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusCreated, createdRecord{ID: id})
}

func (handler *Handler) updateDiagnosis(response http.ResponseWriter, request *http.Request) {
	id, ok := readID(response, request)
	if !ok {
		return
	}
	var input DiagnosisInput
	if !readJSON(response, request, &input, diagnosesFields) {
		return
	}
	if invalidField := input.validateChanges(); invalidField != "" {
		writeValidationError(response, invalidField)
		return
	}
	diagnosis, err := handler.store.UpdateDiagnosis(request.Context(), id, input)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, diagnosis)
}

func (handler *Handler) deleteDiagnosis(response http.ResponseWriter, request *http.Request) {
	id, ok := readID(response, request)
	if !ok {
		return
	}
	if err := handler.store.DeleteDiagnosis(request.Context(), id); err != nil {
		writeError(response, err)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}
