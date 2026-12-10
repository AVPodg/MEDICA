package directory

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/lib/pq"
)

func clinicalError(err error) error {
	var postgresError *pq.Error
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "55000":
			return ErrInvalidStatus
		case "23503":
			return ErrNotFound
		case "23505", "23514", "23502", "22023", "22003":
			return ErrInvalidInput
		}
	}
	return err
}

func scanAppointment(row rowScanner) (Appointment, error) {
	var appointment Appointment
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
	appointment.ScheduledAt = start.In(moscow).Format(time.RFC3339Nano)
	return appointment, databaseError(err, false)
}

func readClinicalResult(ctx context.Context, transaction *sql.Tx, id int64) (*ClinicalResult, error) {
	result := &ClinicalResult{Diagnoses: []VisitDiagnosis{}, Prescriptions: []Prescription{}}
	var conclusion string
	err := transaction.QueryRowContext(ctx, "SELECT conclusion_text FROM medical_conclusion WHERE appointment_id = $1", id).Scan(&conclusion)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if err == nil {
		result.Conclusion = &conclusion
	}
	rows, err := transaction.QueryContext(ctx, `
  SELECT diagnosis_id, is_primary, COALESCE(notes, '')
  FROM appointment_diagnosis WHERE appointment_id = $1 ORDER BY diagnosis_id`, id)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var diagnosis VisitDiagnosis
		if err := rows.Scan(&diagnosis.DiagnosisID, &diagnosis.Primary, &diagnosis.Note); err != nil {
			rows.Close()
			return nil, err
		}
		result.Diagnoses = append(result.Diagnoses, diagnosis)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	rows, err = transaction.QueryContext(ctx, `
  SELECT medication_name, single_dose, dose_unit, times_per_day, duration_days, COALESCE(instructions, '')
  FROM prescription WHERE appointment_id = $1 ORDER BY prescription_id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var prescription Prescription
		if err := rows.Scan(&prescription.Medication, &prescription.Dose, &prescription.Unit, &prescription.TimesPerDay, &prescription.Days, &prescription.Instructions); err != nil {
			return nil, err
		}
		result.Prescriptions = append(result.Prescriptions, prescription)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if result.Conclusion == nil && len(result.Diagnoses) == 0 && len(result.Prescriptions) == 0 {
		return nil, nil
	}
	return result, nil
}

func (store *PostgresStore) GetAppointment(ctx context.Context, id int64) (Appointment, error) {
	transaction, err := store.database.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return Appointment{}, err
	}
	defer transaction.Rollback()
	appointment, err := readAppointment(ctx, transaction, id)
	if err != nil {
		return Appointment{}, err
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

func (store *PostgresStore) CloseVisit(ctx context.Context, id int64, input CloseVisitRequest) (Appointment, error) {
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
		return Appointment{}, err
	}
	prescriptionJSON, err := json.Marshal(prescriptions)
	if err != nil {
		return Appointment{}, err
	}
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return Appointment{}, err
	}
	defer transaction.Rollback()
	if _, err := readAppointment(ctx, transaction, id); err != nil {
		return Appointment{}, err
	}
	const query = `SELECT close_visit($1, $2, $3::jsonb, $4::jsonb)`
	var appointmentID int64
	err = transaction.QueryRowContext(ctx, query, id, input.Conclusion, string(diagnosisJSON), string(prescriptionJSON)).Scan(&appointmentID)
	if err != nil {
		return Appointment{}, clinicalError(err)
	}
	appointment, err := readAppointment(ctx, transaction, appointmentID)
	if err != nil {
		return Appointment{}, err
	}
	if err := transaction.Commit(); err != nil {
		return Appointment{}, clinicalError(err)
	}
	return appointment, nil
}

func requireRecord(ctx context.Context, transaction *sql.Tx, query string, id int64) error {
	var exists bool
	if err := transaction.QueryRowContext(ctx, query, id).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}
	return nil
}

func (store *PostgresStore) ListAppointments(ctx context.Context, options AppointmentOptions) (Page[Appointment], error) {
	page := Page[Appointment]{Items: []Appointment{}, Limit: options.Page.Limit, Offset: options.Page.Offset}
	transaction, err := store.database.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return page, err
	}
	defer transaction.Rollback()
	if options.PatientID != nil {
		if err := requireRecord(ctx, transaction, "SELECT EXISTS (SELECT FROM patient WHERE patient_id = $1)", *options.PatientID); err != nil {
			return page, err
		}
	}
	if options.DoctorID != nil {
		if err := requireRecord(ctx, transaction, "SELECT EXISTS (SELECT FROM doctor WHERE doctor_id = $1)", *options.DoctorID); err != nil {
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
	for index := range page.Items {
		page.Items[index].Result, err = readClinicalResult(ctx, transaction, page.Items[index].ID)
		if err != nil {
			return page, err
		}
	}
	return page, transaction.Commit()
}
