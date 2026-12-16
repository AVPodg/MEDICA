package handler

import (
	"net/http"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

var doctorsFields = []string{
	"fullName",
	"licenseNumber",
	"specialtyId",
	"active",
}

func (handler *directoryHandler) listDoctors(response http.ResponseWriter, request *http.Request) {
	options, invalidField := ReadListOptions(request, []string{"id", "fullName", "licenseNumber"}, []string{"specialtyId", "active", "search"})
	if invalidField != "" {
		WriteValidationError(response, invalidField)
		return
	}
	page, err := handler.service.ListDoctors(request.Context(), options)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, page)
}

func (handler *directoryHandler) getDoctor(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	doctor, err := handler.service.GetDoctor(request.Context(), id)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, doctor)
}

func (handler *directoryHandler) createDoctor(response http.ResponseWriter, request *http.Request) {
	var input model.DoctorInput
	if !ReadJSON(response, request, &input, doctorsFields) {
		return
	}
	id, err := handler.service.CreateDoctor(request.Context(), input)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusCreated, CreatedRecord{ID: id})
}

func (handler *directoryHandler) updateDoctor(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	var input model.DoctorInput
	if !ReadJSON(response, request, &input, doctorsFields) {
		return
	}
	doctor, err := handler.service.UpdateDoctor(request.Context(), id, input)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, doctor)
}

func (handler *directoryHandler) deleteDoctor(response http.ResponseWriter, request *http.Request) {
	id, ok := ReadID(response, request)
	if !ok {
		return
	}
	if err := handler.service.DeleteDoctor(request.Context(), id); err != nil {
		WriteError(response, err)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}
