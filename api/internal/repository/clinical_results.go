package repository

import (
	"context"
	"database/sql"

	"github.com/lib/pq"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

type clinicalResults map[int64]*model.ClinicalResult

func (results clinicalResults) forVisit(id int64) *model.ClinicalResult {
	if results[id] == nil {
		results[id] = &model.ClinicalResult{
			Diagnoses:     []model.VisitDiagnosis{},
			Prescriptions: []model.Prescription{},
		}
	}
	return results[id]
}

func loadClinicalResults(ctx context.Context, tx *sql.Tx, visits []model.Appointment) error {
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
	query := sqlLoadConclusions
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
	query := sqlLoadDiagnoses
	rows, err := tx.QueryContext(ctx, query, pq.Array(ids))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var diagnosis model.VisitDiagnosis
		if err := rows.Scan(&id, &diagnosis.DiagnosisID, &diagnosis.Primary, &diagnosis.Note); err != nil {
			return err
		}
		result := results.forVisit(id)
		result.Diagnoses = append(result.Diagnoses, diagnosis)
	}
	return rows.Err()
}

func (results clinicalResults) loadPrescriptions(ctx context.Context, tx *sql.Tx, ids []int64) error {
	query := sqlLoadPrescriptions
	rows, err := tx.QueryContext(ctx, query, pq.Array(ids))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var item model.Prescription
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
