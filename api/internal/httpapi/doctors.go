package httpapi

import (
	"net/http"

	"github.com/AVPodg/MEDICA/api/internal/directory"
)

var doctorsFields = []string{
	"fullName",
	"licenseNumber",
	"specialtyId",
	"active",
}

func (handler *directoryHandler) listDoctors(response http.ResponseWriter, request *http.Request) {
	options, invalidField := ReadListOptions(request, directory.DoctorsSorts, []string{"specialtyId", "active", "search"})
	if invalidField != "" {
		WriteValidationError(response, invalidField)
		return
	}
	page, err := handler.store.ListDoctors(request.Context(), options)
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
	doctor, err := handler.store.GetDoctor(request.Context(), id)
	if err != nil {
		WriteError(response, err)
		return
	}
	WriteJSON(response, http.StatusOK, doctor)
}

func (handler *directoryHandler) createDoctor(response http.ResponseWriter, request *http.Request) {
	var input directory.DoctorInput
	if !ReadJSON(response, request, &input, doctorsFields) {
		return
	}
	if invalidField := input.ValidateCreation(); invalidField != "" {
		WriteValidationError(response, invalidField)
		return
	}
	doctor := input.ApplyTo(directory.Doctor{Active: true})
	id, err := handler.store.CreateDoctor(request.Context(), doctor)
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
	var input directory.DoctorInput
	if !ReadJSON(response, request, &input, doctorsFields) {
		return
	}
	if invalidField := input.ValidateChanges(); invalidField != "" {
		WriteValidationError(response, invalidField)
		return
	}
	doctor, err := handler.store.UpdateDoctor(request.Context(), id, input)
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
	if err := handler.store.DeleteDoctor(request.Context(), id); err != nil {
		WriteError(response, err)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}
