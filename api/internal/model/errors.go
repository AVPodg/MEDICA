package model

import "errors"

var (
	ErrUnavailable    = errors.New("unavailable")
	ErrDoctorBusy     = errors.New("doctor_busy")
	ErrPatientBusy    = errors.New("patient_busy")
	ErrInactiveDoctor = errors.New("inactive_doctor")
	ErrInvalidStatus  = errors.New("invalid_status")
	ErrInvalidInput   = errors.New("validation_error")
	ErrNotFound       = errors.New("not_found")
	ErrDuplicate      = errors.New("duplicate_record")
	ErrLinked         = errors.New("linked_record")
)
