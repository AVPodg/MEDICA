package storage

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/lib/pq"

	"github.com/AVPodg/MEDICA/api/internal/appointments"
	"github.com/AVPodg/MEDICA/api/internal/directory"
	"github.com/AVPodg/MEDICA/api/internal/model"
	"github.com/AVPodg/MEDICA/api/internal/postgres"
)

func bookingError(err error) error {
	var postgresError *pq.Error
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "23P01":
			switch postgresError.Constraint {
			case "appointment_doctor_no_overlap":
				return model.ErrDoctorBusy
			case "appointment_patient_no_overlap":
				return model.ErrPatientBusy
			}
		case "55000":
			return model.ErrInvalidStatus
		case "23514":
			return model.ErrInactiveDoctor
		case "22007", "22008", "22009", "22023", "23502":
			return model.ErrInvalidInput
		}
	}
	return databaseError(err, false)
}

func (store *PostgresStore) Book(ctx context.Context, input appointments.BookingRequest) (int64, error) {
	const query = `SELECT book($1, $2, $3, $4, $5)`
	start, _ := time.Parse(time.RFC3339, input.ScheduledAt)
	var id int64
	err := store.database.QueryRowContext(
		ctx, query,
		input.PatientID,
		input.DoctorID,
		start.UTC(),
		input.Duration,
		input.Complaint,
	).Scan(&id)
	return id, bookingError(err)
}

func (store *PostgresStore) RegisterAndBook(ctx context.Context, input appointments.RegistrationRequest) (appointments.RegisteredAppointment, error) {
	const query = `
  SELECT patient_id, appointment_id
  FROM register_and_book($1, $2, $3, $4, $5, $6, $7, $8)`
	patient := input.Patient.ApplyTo(directory.Patient{})
	start, _ := time.Parse(time.RFC3339, input.ScheduledAt)
	var result appointments.RegisteredAppointment
	err := store.database.QueryRowContext(
		ctx, query,
		patient.RecordNumber,
		patient.FullName,
		patient.BirthDate,
		patient.Phone,
		input.DoctorID,
		start.UTC(),
		input.Duration,
		input.Complaint,
	).Scan(&result.PatientID, &result.ID)
	return result, bookingError(err)
}

func requireAppointment(ctx context.Context, transaction *sql.Tx, id int64) error {
	return postgres.RequireRecord(ctx, transaction, "SELECT EXISTS (SELECT FROM appointment WHERE appointment_id = $1)", id)
}

func readAppointment(ctx context.Context, transaction *sql.Tx, id int64) (appointments.Appointment, error) {
	const query = `
  SELECT appointment_id, patient_id, doctor_id, scheduled_at,
         duration_minutes, status, COALESCE(complaint, '')
  FROM appointment
  WHERE appointment_id = $1`
	appointment, err := scanAppointment(transaction.QueryRowContext(ctx, query, id))
	if err != nil {
		return appointments.Appointment{}, err
	}
	items := []appointments.Appointment{appointment}
	err = loadClinicalResults(ctx, transaction, items)
	return items[0], err
}

func (store *PostgresStore) Reschedule(ctx context.Context, id int64, input appointments.RescheduleRequest) (appointments.Appointment, error) {
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return appointments.Appointment{}, err
	}
	defer transaction.Rollback()
	if err := requireAppointment(ctx, transaction, id); err != nil {
		return appointments.Appointment{}, err
	}
	const query = `SELECT reschedule($1, $2, $3)`
	start, _ := time.Parse(time.RFC3339, input.ScheduledAt)
	var appointmentID int64
	err = transaction.QueryRowContext(ctx, query, id, start.UTC(), input.Duration).Scan(&appointmentID)
	if err != nil {
		return appointments.Appointment{}, bookingError(err)
	}
	appointment, err := readAppointment(ctx, transaction, appointmentID)
	if err != nil {
		return appointments.Appointment{}, err
	}
	if err := transaction.Commit(); err != nil {
		return appointments.Appointment{}, bookingError(err)
	}
	return appointment, nil
}

func (store *PostgresStore) Cancel(ctx context.Context, id int64) (appointments.Appointment, error) {
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return appointments.Appointment{}, err
	}
	defer transaction.Rollback()
	if err := requireAppointment(ctx, transaction, id); err != nil {
		return appointments.Appointment{}, err
	}
	const query = `SELECT cancel($1)`
	var appointmentID int64
	err = transaction.QueryRowContext(ctx, query, id).Scan(&appointmentID)
	if err != nil {
		return appointments.Appointment{}, bookingError(err)
	}
	appointment, err := readAppointment(ctx, transaction, appointmentID)
	if err != nil {
		return appointments.Appointment{}, err
	}
	if err := transaction.Commit(); err != nil {
		return appointments.Appointment{}, bookingError(err)
	}
	return appointment, nil
}
