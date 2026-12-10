package dataset

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/lib/pq"
)

type diagnosisInput struct {
	ID      int64 `json:"diagnosis_id"`
	Primary bool  `json:"is_primary"`
}

type prescriptionInput struct {
	Medication   string  `json:"medication_name"`
	Dose         float64 `json:"single_dose"`
	Unit         string  `json:"dose_unit"`
	TimesPerDay  int     `json:"times_per_day"`
	Days         int     `json:"duration_days"`
	Instructions string  `json:"instructions"`
}

func importError(source Source, err error) error {
	reason := err.Error()
	var postgresError *pq.Error
	if errors.As(err, &postgresError) {
		reason = postgresError.Message
		switch postgresError.Code {
		case "23P01":
			if postgresError.Constraint == "appointment_doctor_no_overlap" {
				reason = "интервал врача уже занят"
			} else {
				reason = "интервал пациента уже занят"
			}
		case "23505":
			reason = "повтор уникального значения: " + postgresError.Constraint
		case "23503":
			reason = "нарушена ссылка: " + postgresError.Constraint
		case "42501":
			reason = "недостаточно прав; используйте роль миграций"
		}
	}
	return source.Error("загрузка", reason)
}

func databaseCounts(ctx context.Context, transaction *sql.Tx) (Counts, error) {
	const query = `SELECT
  (SELECT count(*) FROM specialty),
  (SELECT count(*) FROM doctor),
  (SELECT count(*) FROM patient),
  (SELECT count(*) FROM diagnosis),
  (SELECT count(*) FROM appointment),
  (SELECT count(*) FROM appointment_diagnosis),
  (SELECT count(*) FROM medical_conclusion),
  (SELECT count(*) FROM prescription)`
	var counts Counts
	err := transaction.QueryRowContext(ctx, query).Scan(
		&counts.Specialties, &counts.Doctors, &counts.Patients, &counts.Diagnoses,
		&counts.Appointments, &counts.AppointmentDiagnoses, &counts.Conclusions, &counts.Prescriptions,
	)
	return counts, err
}

func difference(after, before Counts) Counts {
	return Counts{
		Specialties:          after.Specialties - before.Specialties,
		Doctors:              after.Doctors - before.Doctors,
		Patients:             after.Patients - before.Patients,
		Diagnoses:            after.Diagnoses - before.Diagnoses,
		Appointments:         after.Appointments - before.Appointments,
		AppointmentDiagnoses: after.AppointmentDiagnoses - before.AppointmentDiagnoses,
		Conclusions:          after.Conclusions - before.Conclusions,
		Prescriptions:        after.Prescriptions - before.Prescriptions,
	}
}

func appointmentsForImport(batch *Batch) []Appointment {
	ordered := make([]Appointment, 0, len(batch.Appointments))
	for _, appointment := range batch.Appointments {
		if appointment.Status == "cancelled" {
			ordered = append(ordered, appointment)
		}
	}
	for _, appointment := range batch.Appointments {
		if appointment.Status != "cancelled" {
			ordered = append(ordered, appointment)
		}
	}
	return ordered
}

func Import(ctx context.Context, database *sql.DB, batch *Batch, progress io.Writer) (Counts, error) {
	if err := batch.Validate(); err != nil {
		return Counts{}, err
	}
	transaction, err := database.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return Counts{}, err
	}
	defer transaction.Rollback()
	before, err := databaseCounts(ctx, transaction)
	if err != nil {
		return Counts{}, err
	}
	specialtyIDs := map[string]int64{}
	for _, item := range batch.Specialties {
		var id int64
		err := transaction.QueryRowContext(ctx, "INSERT INTO specialty(name) VALUES ($1) RETURNING specialty_id", item.Name).Scan(&id)
		if err != nil {
			return Counts{}, importError(item.Source, err)
		}
		specialtyIDs[item.Key] = id
	}
	doctorIDs := map[string]int64{}
	for _, item := range batch.Doctors {
		const query = `INSERT INTO doctor(specialty_id,license_number,full_name,is_active) VALUES ($1,$2,$3,$4) RETURNING doctor_id`
		var id int64
		err := transaction.QueryRowContext(ctx, query, specialtyIDs[item.SpecialtyKey], item.License, item.Name, item.Active).Scan(&id)
		if err != nil {
			return Counts{}, importError(item.Source, err)
		}
		doctorIDs[item.Key] = id
	}
	patientIDs := map[string]int64{}
	for _, item := range batch.Patients {
		const query = `INSERT INTO patient(medical_record_number,full_name,birth_date,phone) VALUES ($1,$2,$3,$4) RETURNING patient_id`
		var id int64
		err := transaction.QueryRowContext(ctx, query, item.RecordNumber, item.Name, item.BirthDate, item.Phone).Scan(&id)
		if err != nil {
			return Counts{}, importError(item.Source, err)
		}
		patientIDs[item.Key] = id
	}
	diagnosisIDs := map[string]int64{}
	for _, item := range batch.Diagnoses {
		var id int64
		err := transaction.QueryRowContext(
			ctx,
			"INSERT INTO diagnosis(code,name) VALUES ($1,$2) RETURNING diagnosis_id",
			item.Code,
			item.Name,
		).Scan(&id)
		if err != nil {
			return Counts{}, importError(item.Source, err)
		}
		diagnosisIDs[item.Key] = id
	}
	prescriptions := map[string][]prescriptionInput{}
	for _, item := range batch.Prescriptions {
		prescriptions[item.AppointmentKey] = append(prescriptions[item.AppointmentKey], prescriptionInput{
			Medication:   item.Medication,
			Dose:         item.Dose,
			Unit:         item.Unit,
			TimesPerDay:  item.TimesPerDay,
			Days:         item.Days,
			Instructions: item.Instructions,
		})
	}
	for index, item := range appointmentsForImport(batch) {
		var id int64
		err := transaction.QueryRowContext(
			ctx,
			"SELECT book($1,$2,$3,$4,$5)",
			patientIDs[item.PatientKey],
			doctorIDs[item.DoctorKey],
			item.Start.UTC(),
			item.Duration,
			item.Complaint,
		).Scan(&id)
		if err != nil {
			return Counts{}, importError(item.Source, err)
		}
		switch item.Status {
		case "completed":
			diagnoses := []diagnosisInput{{ID: diagnosisIDs[item.DiagnosisKey], Primary: true}}
			prescriptionRows := prescriptions[item.Key]
			if prescriptionRows == nil {
				prescriptionRows = []prescriptionInput{}
			}
			diagnosisJSON, err := json.Marshal(diagnoses)
			if err != nil {
				return Counts{}, importError(item.Source, err)
			}
			prescriptionJSON, err := json.Marshal(prescriptionRows)
			if err != nil {
				return Counts{}, importError(item.Source, err)
			}
			var closedID int64
			err = transaction.QueryRowContext(
				ctx,
				"SELECT close_visit($1,$2,$3::jsonb,$4::jsonb)",
				id,
				item.Conclusion,
				string(diagnosisJSON),
				string(prescriptionJSON),
			).Scan(&closedID)
			if err != nil {
				return Counts{}, importError(item.Source, err)
			}
		case "cancelled":
			var cancelledID int64
			if err := transaction.QueryRowContext(ctx, "SELECT cancel($1)", id).Scan(&cancelledID); err != nil {
				return Counts{}, importError(item.Source, err)
			}
		}
		if (index+1)%10000 == 0 && progress != nil {
			fmt.Fprintf(progress, "Подготовлено приёмов: %d из %d; транзакция ещё не зафиксирована\n", index+1, len(batch.Appointments))
		}
	}
	after, err := databaseCounts(ctx, transaction)
	if err != nil {
		return Counts{}, err
	}
	actual := difference(after, before)
	if actual != batch.Counts() {
		return Counts{}, fmt.Errorf("фактические количества не совпадают с партией: %+v", actual)
	}
	if _, err := transaction.ExecContext(ctx, "REFRESH MATERIALIZED VIEW weekly_doctor_workload"); err != nil {
		return Counts{}, err
	}
	if err := transaction.Commit(); err != nil {
		return Counts{}, err
	}
	return actual, nil
}
