package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

func (store *PostgresStore) Book(ctx context.Context, input model.BookingRequest) (output int64, returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	query := sqlBook
	start := input.ScheduledAt
	var id int64
	err := store.database.QueryRowContext(
		ctx, query,
		input.PatientID,
		input.DoctorID,
		start.UTC(),
		int64(input.Duration/time.Minute),
		input.Complaint,
	).Scan(&id)
	return id, bookingError(err)
}

func (store *PostgresStore) RegisterAndBook(ctx context.Context, input model.RegistrationRequest) (output model.RegisteredAppointment, returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	query := sqlRegisterAndBook
	patient := input.Patient.ApplyTo(model.Patient{})
	start := input.ScheduledAt
	var result model.RegisteredAppointment
	err := store.database.QueryRowContext(
		ctx, query,
		patient.RecordNumber,
		patient.FullName,
		patient.BirthDate.Time(),
		patient.Phone,
		input.DoctorID,
		start.UTC(),
		int64(input.Duration/time.Minute),
		input.Complaint,
	).Scan(&result.PatientID, &result.ID)
	return result, bookingError(err)
}

func requireAppointment(ctx context.Context, transaction *sql.Tx, id int64) error {
	return requireRecord(ctx, transaction, sqlAppointmentExists, id)
}

func readAppointment(ctx context.Context, transaction *sql.Tx, id int64) (model.Appointment, error) {
	query := sqlReadAppointment
	appointment, err := scanAppointment(transaction.QueryRowContext(ctx, query, id))
	if err != nil {
		return model.Appointment{}, err
	}
	items := []model.Appointment{appointment}
	err = loadClinicalResults(ctx, transaction, items)
	return items[0], err
}

func (store *PostgresStore) Reschedule(ctx context.Context, id int64, input model.RescheduleRequest) (output model.Appointment, returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return model.Appointment{}, err
	}
	defer transaction.Rollback()
	if err := requireAppointment(ctx, transaction, id); err != nil {
		return model.Appointment{}, err
	}
	query := sqlReschedule
	start := input.ScheduledAt
	var appointmentID int64
	err = transaction.QueryRowContext(ctx, query, id, start.UTC(), int64(input.Duration/time.Minute)).Scan(&appointmentID)
	if err != nil {
		return model.Appointment{}, bookingError(err)
	}
	appointment, err := readAppointment(ctx, transaction, appointmentID)
	if err != nil {
		return model.Appointment{}, err
	}
	if err := transaction.Commit(); err != nil {
		return model.Appointment{}, bookingError(err)
	}
	return appointment, nil
}

func (store *PostgresStore) Cancel(ctx context.Context, id int64) (output model.Appointment, returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return model.Appointment{}, err
	}
	defer transaction.Rollback()
	if err := requireAppointment(ctx, transaction, id); err != nil {
		return model.Appointment{}, err
	}
	query := sqlCancel
	var appointmentID int64
	err = transaction.QueryRowContext(ctx, query, id).Scan(&appointmentID)
	if err != nil {
		return model.Appointment{}, bookingError(err)
	}
	appointment, err := readAppointment(ctx, transaction, appointmentID)
	if err != nil {
		return model.Appointment{}, err
	}
	if err := transaction.Commit(); err != nil {
		return model.Appointment{}, bookingError(err)
	}
	return appointment, nil
}
