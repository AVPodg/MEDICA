package repository

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

//go:embed sql/self/identify.sql
var sqlIdentify string

//go:embed sql/self/visits.sql
var sqlOwnVisits string

//go:embed sql/self/slots.sql
var sqlFreeSlots string

//go:embed sql/self/change.sql
var sqlChangeVisit string

func (store *PostgresStore) Identify(ctx context.Context, number string, birth model.Date) (model.Patient, error) {
	return scanPatient(store.database.QueryRowContext(ctx, sqlIdentify, number, birth.Time()))
}

func (store *PostgresStore) OwnVisit(ctx context.Context, patientID, id int64) (model.Appointment, error) {
	return scanAppointment(store.database.QueryRowContext(ctx, sqlOwnVisits, patientID, id))
}

func (store *PostgresStore) OwnVisits(ctx context.Context, patientID int64) ([]model.Appointment, error) {
	rows, err := store.database.QueryContext(ctx, sqlOwnVisits, patientID, nil)
	if err != nil {
		return nil, databaseError(err, false)
	}
	defer rows.Close()
	visits := []model.Appointment{}
	for rows.Next() {
		visit, err := scanAppointment(rows)
		if err != nil {
			return nil, err
		}
		visits = append(visits, visit)
	}
	return visits, databaseError(rows.Err(), false)
}

func (store *PostgresStore) FreeSlots(ctx context.Context, patientID, doctorID int64, start time.Time, duration time.Duration, ignore int64) ([]string, error) {
	rows, err := store.database.QueryContext(ctx, sqlFreeSlots, patientID, doctorID, start, int(duration/time.Minute), ignore)
	if err != nil {
		return nil, databaseError(err, false)
	}
	defer rows.Close()
	times := []string{}
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, databaseError(err, false)
		}
		times = append(times, t)
	}
	return times, databaseError(rows.Err(), false)
}

func (store *PostgresStore) ChangeOwnVisit(ctx context.Context, patientID, id int64, start *time.Time) error {
	var changed int64
	err := store.database.QueryRowContext(ctx, sqlChangeVisit, patientID, id, start).Scan(&changed)
	if errors.Is(err, sql.ErrNoRows) {
		return model.ErrInvalidStatus
	}
	return bookingError(err)
}
