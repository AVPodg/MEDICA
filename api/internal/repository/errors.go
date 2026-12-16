package repository

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"

	"github.com/lib/pq"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

const (
	uniqueViolation          = "23505"
	foreignKeyViolation      = "23503"
	exclusionViolation       = "23P01"
	invalidState             = "55000"
	checkViolation           = "23514"
	invalidDateTimeFormat    = "22007"
	dateTimeOverflow         = "22008"
	invalidTimeZone          = "22009"
	invalidParameter         = "22023"
	notNullViolation         = "23502"
	numericOverflow          = "22003"
	adminShutdown            = "57P01"
	cannotConnectNow         = "57P03"
	tooManyConnections       = "53300"
	doctorOverlapConstraint  = "appointment_doctor_no_overlap"
	patientOverlapConstraint = "appointment_patient_no_overlap"
	connectionExceptionClass = "08"
)

func databaseError(err error, deleting bool) error {
	if errors.Is(err, model.ErrUnavailable) {
		return err
	}
	if unavailable(err) {
		return fmt.Errorf("%w: %w", model.ErrUnavailable, err)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return model.ErrNotFound
	}
	var postgresError *pq.Error
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case uniqueViolation:
			return model.ErrDuplicate
		case foreignKeyViolation:
			if deleting {
				return model.ErrLinked
			}
			return model.ErrNotFound
		}
	}
	return err
}

func bookingError(err error) error {
	var postgresError *pq.Error
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case exclusionViolation:
			switch postgresError.Constraint {
			case doctorOverlapConstraint:
				return model.ErrDoctorBusy
			case patientOverlapConstraint:
				return model.ErrPatientBusy
			}
		case invalidState:
			return model.ErrInvalidStatus
		case checkViolation:
			return model.ErrInactiveDoctor
		case invalidDateTimeFormat, dateTimeOverflow, invalidTimeZone, invalidParameter, notNullViolation:
			return model.ErrInvalidInput
		}
	}
	return databaseError(err, false)
}

func clinicalError(err error) error {
	var postgresError *pq.Error
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case invalidState:
			return model.ErrInvalidStatus
		case foreignKeyViolation:
			return model.ErrNotFound
		case uniqueViolation, checkViolation, notNullViolation, invalidParameter, numericOverflow:
			return model.ErrInvalidInput
		}
	}
	return err
}

func unavailable(err error) bool {
	var networkError net.Error
	if errors.As(err, &networkError) || errors.Is(err, io.EOF) || errors.Is(err, driver.ErrBadConn) {
		return true
	}
	var postgresError *pq.Error
	if !errors.As(err, &postgresError) {
		return false
	}
	code := string(postgresError.Code)
	return strings.HasPrefix(code, connectionExceptionClass) || code == adminShutdown || code == cannotConnectNow || code == tooManyConnections
}
