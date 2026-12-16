package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

func scanAppointment(row rowScanner) (model.Appointment, error) {
	var appointment model.Appointment
	var start time.Time
	var durationMinutes int
	err := row.Scan(
		&appointment.ID,
		&appointment.PatientID,
		&appointment.DoctorID,
		&start,
		&durationMinutes,
		&appointment.Status,
		&appointment.Complaint,
	)
	appointment.ScheduledAt = start.UTC()
	appointment.Duration = time.Duration(durationMinutes) * time.Minute
	return appointment, databaseError(err, false)
}

func (store *PostgresStore) GetAppointment(ctx context.Context, id int64) (output model.Appointment, returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	transaction, err := store.database.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return model.Appointment{}, err
	}
	defer transaction.Rollback()
	appointment, err := readAppointment(ctx, transaction, id)
	if err != nil {
		return model.Appointment{}, err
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

func (store *PostgresStore) CloseVisit(ctx context.Context, id int64, input model.CloseVisitRequest) (output model.Appointment, returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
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
		return model.Appointment{}, err
	}
	prescriptionJSON, err := json.Marshal(prescriptions)
	if err != nil {
		return model.Appointment{}, err
	}
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return model.Appointment{}, err
	}
	defer transaction.Rollback()
	if err := requireAppointment(ctx, transaction, id); err != nil {
		return model.Appointment{}, err
	}
	query := sqlCloseVisit
	var appointmentID int64
	err = transaction.QueryRowContext(ctx, query, id, input.Conclusion, string(diagnosisJSON), string(prescriptionJSON)).Scan(&appointmentID)
	if err != nil {
		return model.Appointment{}, clinicalError(err)
	}
	appointment, err := readAppointment(ctx, transaction, appointmentID)
	if err != nil {
		return model.Appointment{}, err
	}
	if err := transaction.Commit(); err != nil {
		return model.Appointment{}, clinicalError(err)
	}
	return appointment, nil
}

func (store *PostgresStore) ListAppointments(ctx context.Context, options model.AppointmentOptions) (output model.Page[model.Appointment], returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	page := model.Page[model.Appointment]{Items: []model.Appointment{}, Limit: options.Page.Limit, Offset: options.Page.Offset}
	transaction, err := store.database.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return page, err
	}
	defer transaction.Rollback()
	if options.PatientID != nil {
		if err := requireRecord(ctx, transaction, sqlPatientExists, *options.PatientID); err != nil {
			return page, err
		}
	}
	if options.DoctorID != nil {
		if err := requireRecord(ctx, transaction, sqlDoctorExists, *options.DoctorID); err != nil {
			return page, err
		}
	}

	arguments := []any{options.PatientID, options.DoctorID, options.Status, options.From, options.To}
	err = transaction.QueryRowContext(ctx, sqlCountAppointments, arguments...).Scan(&page.Total)
	if err != nil {
		return page, err
	}
	order := sqlOrder(options.Page.Sort, map[string]string{"id": "appointment_id", "scheduledAt": "scheduled_at"})
	query := strings.ReplaceAll(sqlListAppointments, "{{order}}", order)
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
