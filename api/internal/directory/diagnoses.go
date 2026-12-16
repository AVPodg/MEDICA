package directory

import (
	"net/http"

	"github.com/AVPodg/MEDICA/api/internal/httpapi"
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

type Diagnosis struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type DiagnosisInput struct {
	Code *string `json:"code"`
	Name *string `json:"name"`
}

func (input DiagnosisInput) ValidateCreation() string {
	if input.Code == nil {
		return "code"
	}
	if input.Name == nil {
		return "name"
	}
	return input.validateChanges()
}

func (input DiagnosisInput) validateChanges() string {
	if input.Code != nil && !validation.ValidRequiredText(*input.Code, 12) {
		return "code"
	}
	if input.Name != nil && !validation.ValidRequiredText(*input.Name, 0) {
		return "name"
	}
	return ""
}

func (input DiagnosisInput) ApplyTo(current Diagnosis) Diagnosis {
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
var DiagnosesSorts = map[string]string{
	"id":   "diagnosis_id",
	"code": "code",
	"name": "name",
}

func (handler *Handler) listDiagnoses(response http.ResponseWriter, request *http.Request) {
	options, invalidField := httpapi.ReadListOptions(request, DiagnosesSorts, []string{"code", "search"})
	if invalidField != "" {
		httpapi.WriteValidationError(response, invalidField)
		return
	}
	page, err := handler.store.ListDiagnoses(request.Context(), options)
	if err != nil {
		httpapi.WriteError(response, err)
		return
	}
	httpapi.WriteJSON(response, http.StatusOK, page)
}

func (handler *Handler) getDiagnosis(response http.ResponseWriter, request *http.Request) {
	id, ok := httpapi.ReadID(response, request)
	if !ok {
		return
	}
	diagnosis, err := handler.store.GetDiagnosis(request.Context(), id)
	if err != nil {
		httpapi.WriteError(response, err)
		return
	}
	httpapi.WriteJSON(response, http.StatusOK, diagnosis)
}

func (handler *Handler) createDiagnosis(response http.ResponseWriter, request *http.Request) {
	var input DiagnosisInput
	if !httpapi.ReadJSON(response, request, &input, diagnosesFields) {
		return
	}
	if invalidField := input.ValidateCreation(); invalidField != "" {
		httpapi.WriteValidationError(response, invalidField)
		return
	}
	diagnosis := input.ApplyTo(Diagnosis{})
	id, err := handler.store.CreateDiagnosis(request.Context(), diagnosis)
	if err != nil {
		httpapi.WriteError(response, err)
		return
	}
	httpapi.WriteJSON(response, http.StatusCreated, httpapi.CreatedRecord{ID: id})
}

func (handler *Handler) updateDiagnosis(response http.ResponseWriter, request *http.Request) {
	id, ok := httpapi.ReadID(response, request)
	if !ok {
		return
	}
	var input DiagnosisInput
	if !httpapi.ReadJSON(response, request, &input, diagnosesFields) {
		return
	}
	if invalidField := input.validateChanges(); invalidField != "" {
		httpapi.WriteValidationError(response, invalidField)
		return
	}
	diagnosis, err := handler.store.UpdateDiagnosis(request.Context(), id, input)
	if err != nil {
		httpapi.WriteError(response, err)
		return
	}
	httpapi.WriteJSON(response, http.StatusOK, diagnosis)
}

func (handler *Handler) deleteDiagnosis(response http.ResponseWriter, request *http.Request) {
	id, ok := httpapi.ReadID(response, request)
	if !ok {
		return
	}
	if err := handler.store.DeleteDiagnosis(request.Context(), id); err != nil {
		httpapi.WriteError(response, err)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}
