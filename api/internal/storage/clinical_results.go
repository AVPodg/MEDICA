package storage

import (
	"context"
	"database/sql"

	"github.com/lib/pq"

	"github.com/AVPodg/MEDICA/api/internal/appointments"
)

type clinicalResults map[int64]*appointments.ClinicalResult

func (results clinicalResults) forVisit(id int64) *appointments.ClinicalResult {
	if results[id] == nil {
		results[id] = &appointments.ClinicalResult{
			Diagnoses:     []appointments.VisitDiagnosis{},
			Prescriptions: []appointments.Prescription{},
		}
	}
	return results[id]
}

func loadClinicalResults(ctx context.Context, tx *sql.Tx, visits []appointments.Appointment) error {
	if len(visits) == 0 {
		return nil
	}
	ids := make([]int64, len(visits))
	for i, visit := range visits {
		ids[i] = visit.ID
	}

	results := make(clinicalResults)
	if err := results.loadConclusions(ctx, tx, ids); err != nil {
		return err
	}
	if err := results.loadDiagnoses(ctx, tx, ids); err != nil {
		return err
	}
	if err := results.loadPrescriptions(ctx, tx, ids); err != nil {
		return err
	}
	for i, visit := range visits {
		visits[i].Result = results[visit.ID]
	}
	return nil
}

func (results clinicalResults) loadConclusions(ctx context.Context, tx *sql.Tx, ids []int64) error {
	const query = `
        SELECT appointment_id, conclusion_text
        FROM medical_conclusion
        WHERE appointment_id = ANY($1)`
	rows, err := tx.QueryContext(ctx, query, pq.Array(ids))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var text string
		if err := rows.Scan(&id, &text); err != nil {
			return err
		}
		results.forVisit(id).Conclusion = &text
	}
	return rows.Err()
}

func (results clinicalResults) loadDiagnoses(ctx context.Context, tx *sql.Tx, ids []int64) error {
	const query = `
        SELECT appointment_id, diagnosis_id, is_primary, COALESCE(notes, '')
        FROM appointment_diagnosis
        WHERE appointment_id = ANY($1)
        ORDER BY appointment_id, diagnosis_id`
	rows, err := tx.QueryContext(ctx, query, pq.Array(ids))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var diagnosis appointments.VisitDiagnosis
		if err := rows.Scan(&id, &diagnosis.DiagnosisID, &diagnosis.Primary, &diagnosis.Note); err != nil {
			return err
		}
		result := results.forVisit(id)
		result.Diagnoses = append(result.Diagnoses, diagnosis)
	}
	return rows.Err()
}

func (results clinicalResults) loadPrescriptions(ctx context.Context, tx *sql.Tx, ids []int64) error {
	const query = `
        SELECT appointment_id, medication_name, single_dose, dose_unit,
               times_per_day, duration_days, COALESCE(instructions, '')
        FROM prescription
        WHERE appointment_id = ANY($1)
        ORDER BY appointment_id, prescription_id`
	rows, err := tx.QueryContext(ctx, query, pq.Array(ids))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var item appointments.Prescription
		err := rows.Scan(&id, &item.Medication, &item.Dose, &item.Unit,
			&item.TimesPerDay, &item.Days, &item.Instructions)
		if err != nil {
			return err
		}
		result := results.forVisit(id)
		result.Prescriptions = append(result.Prescriptions, item)
	}
	return rows.Err()
}
