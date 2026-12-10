package directory

import "net/http"

type Doctor struct {
	ID            int64  `json:"id"`
	FullName      string `json:"fullName"`
	LicenseNumber string `json:"licenseNumber"`
	SpecialtyID   int64  `json:"specialtyId"`
	Active        bool   `json:"active"`
}

type DoctorInput struct {
	FullName      *string `json:"fullName"`
	LicenseNumber *string `json:"licenseNumber"`
	SpecialtyID   *int64  `json:"specialtyId"`
	Active        *bool   `json:"active"`
}

func (input DoctorInput) validateCreation() string {
	if input.FullName == nil {
		return "fullName"
	}
	if input.LicenseNumber == nil {
		return "licenseNumber"
	}
	if input.SpecialtyID == nil {
		return "specialtyId"
	}
	return input.validateChanges()
}

func (input DoctorInput) validateChanges() string {
	if input.FullName != nil && !validRequiredText(*input.FullName, 0) {
		return "fullName"
	}
	if input.LicenseNumber != nil && !validRequiredText(*input.LicenseNumber, 30) {
		return "licenseNumber"
	}
	if input.SpecialtyID != nil && (*input.SpecialtyID < 1 || *input.SpecialtyID > maximumID) {
		return "specialtyId"
	}
	return ""
}

func (input DoctorInput) applyTo(current Doctor) Doctor {
	if input.FullName != nil {
		current.FullName = *input.FullName
	}
	if input.LicenseNumber != nil {
		current.LicenseNumber = *input.LicenseNumber
	}
	if input.SpecialtyID != nil {
		current.SpecialtyID = *input.SpecialtyID
	}
	if input.Active != nil {
		current.Active = *input.Active
	}
	return current
}

var doctorsFields = []string{
	"fullName",
	"licenseNumber",
	"specialtyId",
	"active",
}
var doctorsSorts = map[string]string{
	"id":            "doctor_id",
	"fullName":      "full_name",
	"licenseNumber": "license_number",
}

func (handler *Handler) listDoctors(response http.ResponseWriter, request *http.Request) {
	options, invalidField := readListOptions(request, doctorsSorts, []string{"specialtyId", "active", "search"})
	if invalidField != "" {
		writeValidationError(response, invalidField)
		return
	}
	page, err := handler.store.ListDoctors(request.Context(), options)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, page)
}

func (handler *Handler) getDoctor(response http.ResponseWriter, request *http.Request) {
	id, ok := readID(response, request)
	if !ok {
		return
	}
	doctor, err := handler.store.GetDoctor(request.Context(), id)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, doctor)
}

func (handler *Handler) createDoctor(response http.ResponseWriter, request *http.Request) {
	var input DoctorInput
	if !readJSON(response, request, &input, doctorsFields) {
		return
	}
	if invalidField := input.validateCreation(); invalidField != "" {
		writeValidationError(response, invalidField)
		return
	}
	doctor := input.applyTo(Doctor{Active: true})
	id, err := handler.store.CreateDoctor(request.Context(), doctor)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusCreated, createdRecord{ID: id})
}

func (handler *Handler) updateDoctor(response http.ResponseWriter, request *http.Request) {
	id, ok := readID(response, request)
	if !ok {
		return
	}
	var input DoctorInput
	if !readJSON(response, request, &input, doctorsFields) {
		return
	}
	if invalidField := input.validateChanges(); invalidField != "" {
		writeValidationError(response, invalidField)
		return
	}
	doctor, err := handler.store.UpdateDoctor(request.Context(), id, input)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, doctor)
}

func (handler *Handler) deleteDoctor(response http.ResponseWriter, request *http.Request) {
	id, ok := readID(response, request)
	if !ok {
		return
	}
	if err := handler.store.DeleteDoctor(request.Context(), id); err != nil {
		writeError(response, err)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}
