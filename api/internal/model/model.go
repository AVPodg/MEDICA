package model

import (
	"errors"
)

type Page[T any] struct {
	Items  []T `json:"items"`
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type ListOptions struct {
	Limit        int
	Offset       int
	Sort         string
	Search       string
	RecordNumber *string
	Code         *string
	SpecialtyID  *int64
	Active       *bool
}

var (
	ErrDoctorBusy     = errors.New("doctor_busy")
	ErrPatientBusy    = errors.New("patient_busy")
	ErrInactiveDoctor = errors.New("inactive_doctor")
	ErrInvalidStatus  = errors.New("invalid_status")
	ErrInvalidInput   = errors.New("validation_error")
	ErrNotFound       = errors.New("not_found")
	ErrDuplicate      = errors.New("duplicate_record")
	ErrLinked         = errors.New("linked_record")
)
