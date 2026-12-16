package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/lib/pq"

	"github.com/AVPodg/MEDICA/api/internal/appointments"
	"github.com/AVPodg/MEDICA/api/internal/model"
	"github.com/AVPodg/MEDICA/api/internal/postgres"
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

func clinicalError(err error) error {
	var postgresError *pq.Error
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "55000":
			return model.ErrInvalidStatus
		case "23503":
			return model.ErrNotFound
		case "23505", "23514", "23502", "22023", "22003":
			return model.ErrInvalidInput
		}
	}
	return err
}

func scanAppointment(row rowScanner) (appointments.Appointment, error) {
	var appointment appointments.Appointment
	var start time.Time
	err := row.Scan(
		&appointment.ID,
		&appointment.PatientID,
		&appointment.DoctorID,
		&start,
		&appointment.Duration,
		&appointment.Status,
		&appointment.Complaint,
	)
	appointment.ScheduledAt = start.In(validation.Moscow).Format(time.RFC3339Nano)
	return appointment, databaseError(err, false)
}

func (store *PostgresStore) GetAppointment(ctx context.Context, id int64) (appointments.Appointment, error) {
	transaction, err := store.database.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return appointments.Appointment{}, err
	}
	defer transaction.Rollback()
	appointment, err := readAppointment(ctx, transaction, id)
	if err != nil {
		return appointments.Appointment{}, err
	}
	return appointment, transaction.Commit()
}

type visitDiagnosisSQL struct {
	DiagnosisID int64  `json:"diagnosis_id"`
	Primary     bool   `json:"is_primary"`
	Note        string `json:"notes"`
}

type prescriptionSQL struct {
	Medication   string  `json:"medication_name"`
	Dose         float64 `json:"single_dose"`
	Unit         string  `json:"dose_unit"`
	TimesPerDay  int     `json:"times_per_day"`
	Days         int     `json:"duration_days"`
	Instructions string  `json:"instructions"`
}

func (store *PostgresStore) CloseVisit(ctx context.Context, id int64, input appointments.CloseVisitRequest) (appointments.Appointment, error) {
	diagnoses := make([]visitDiagnosisSQL, len(input.Diagnoses))
	for index, diagnosis := range input.Diagnoses {
		diagnoses[index] = visitDiagnosisSQL{DiagnosisID: diagnosis.DiagnosisID, Primary: diagnosis.Primary, Note: diagnosis.Note}
	}
	prescriptions := make([]prescriptionSQL, len(input.Prescriptions))
	for index, prescription := range input.Prescriptions {
		prescriptions[index] = prescriptionSQL{
			Medication:   prescription.Medication,
			Dose:         prescription.Dose,
			Unit:         prescription.Unit,
			TimesPerDay:  prescription.TimesPerDay,
			Days:         prescription.Days,
			Instructions: prescription.Instructions,
		}
	}
	diagnosisJSON, err := json.Marshal(diagnoses)
	if err != nil {
		return appointments.Appointment{}, err
	}
	prescriptionJSON, err := json.Marshal(prescriptions)
	if err != nil {
		return appointments.Appointment{}, err
	}
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return appointments.Appointment{}, err
	}
	defer transaction.Rollback()
	if err := requireAppointment(ctx, transaction, id); err != nil {
		return appointments.Appointment{}, err
	}
	const query = `SELECT close_visit($1, $2, $3::jsonb, $4::jsonb)`
	var appointmentID int64
	err = transaction.QueryRowContext(ctx, query, id, input.Conclusion, string(diagnosisJSON), string(prescriptionJSON)).Scan(&appointmentID)
	if err != nil {
		return appointments.Appointment{}, clinicalError(err)
	}
	appointment, err := readAppointment(ctx, transaction, appointmentID)
	if err != nil {
		return appointments.Appointment{}, err
	}
	if err := transaction.Commit(); err != nil {
		return appointments.Appointment{}, clinicalError(err)
	}
	return appointment, nil
}

func (store *PostgresStore) ListAppointments(ctx context.Context, options appointments.AppointmentOptions) (model.Page[appointments.Appointment], error) {
	page := model.Page[appointments.Appointment]{Items: []appointments.Appointment{}, Limit: options.Page.Limit, Offset: options.Page.Offset}
	transaction, err := store.database.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return page, err
	}
	defer transaction.Rollback()
	if options.PatientID != nil {
		if err := postgres.RequireRecord(ctx, transaction, "SELECT EXISTS (SELECT FROM patient WHERE patient_id = $1)", *options.PatientID); err != nil {
			return page, err
		}
	}
	if options.DoctorID != nil {
		if err := postgres.RequireRecord(ctx, transaction, "SELECT EXISTS (SELECT FROM doctor WHERE doctor_id = $1)", *options.DoctorID); err != nil {
			return page, err
		}
	}
	const conditions = `
  WHERE ($1::bigint IS NULL OR patient_id = $1)
    AND ($2::bigint IS NULL OR doctor_id = $2)
    AND ($3 = '' OR status = $3)
    AND ($4::timestamptz IS NULL OR scheduled_at >= $4)
    AND ($5::timestamptz IS NULL OR scheduled_at < $5)`
	arguments := []any{options.PatientID, options.DoctorID, options.Status, options.From, options.To}
	err = transaction.QueryRowContext(ctx, "SELECT count(*) FROM appointment "+conditions, arguments...).Scan(&page.Total)
	if err != nil {
		return page, err
	}
	order := sqlOrder(options.Page.Sort, map[string]string{"id": "appointment_id", "scheduledAt": "scheduled_at"})
	query := `
 SELECT appointment_id, patient_id, doctor_id, scheduled_at,
        duration_minutes, status, COALESCE(complaint, '')
 FROM appointment ` + conditions + `
 ORDER BY ` + order + `
 LIMIT $6 OFFSET $7`
	arguments = append(arguments, options.Page.Limit, options.Page.Offset)
	rows, err := transaction.QueryContext(ctx, query, arguments...)
	if err != nil {
		return page, err
	}
	for rows.Next() {
		appointment, err := scanAppointment(rows)
		if err != nil {
			rows.Close()
			return page, err
		}
		page.Items = append(page.Items, appointment)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return page, err
	}
	if err := loadClinicalResults(ctx, transaction, page.Items); err != nil {
		return page, err
	}
	return page, transaction.Commit()
}
