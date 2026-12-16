package main

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	allScenarios       = "all"
	doctorSchedule     = "doctor-schedule"
	weeklyWorkload     = "weekly-workload"
	monthlyDiagnoses   = "monthly-diagnoses"
	insertAppointments = "insert-100-appointments"
	scenarioNames      = allScenarios + ", " + doctorSchedule + ", " + weeklyWorkload + ", " + monthlyDiagnoses + ", " + insertAppointments
)

func validScenario(name string) bool {
	switch name {
	case allScenarios, doctorSchedule, weeklyWorkload, monthlyDiagnoses, insertAppointments:
		return true
	}
	return false
}

func loadQueries(ctx context.Context, transaction *sql.Tx, directory, scenario string) ([]benchmarkQuery, error) {
	var doctorID, patientID, specialtyID int64
	var writeStart time.Time
	if scenario == allScenarios || scenario == doctorSchedule || scenario == insertAppointments {
		if err := transaction.QueryRowContext(ctx, sqlFindDoctor).Scan(&doctorID); err != nil {
			return nil, err
		}
	}
	if scenario == allScenarios || scenario == weeklyWorkload || scenario == monthlyDiagnoses {
		if err := transaction.QueryRowContext(ctx, sqlFindSpecialty).Scan(&specialtyID); err != nil {
			return nil, err
		}
	}
	if scenario == allScenarios || scenario == insertAppointments {
		if err := transaction.QueryRowContext(ctx, sqlFindPatient).Scan(&patientID); err != nil {
			return nil, err
		}

		if err := transaction.QueryRowContext(ctx, sqlFindWriteInterval).Scan(&writeStart); err != nil {
			return nil, err
		}
	}
	available := []struct {
		query benchmarkQuery
		file  string
	}{
		{benchmarkQuery{Name: doctorSchedule, Arguments: []any{doctorID, "2030-01-07T00:00:00+03:00", "2030-01-14T00:00:00+03:00"}}, "doctor_schedule.sql"},
		{benchmarkQuery{Name: weeklyWorkload, Arguments: []any{specialtyID, "2030-01-07", "2030-01-14"}}, "weekly_doctor_workload.sql"},
		{benchmarkQuery{Name: monthlyDiagnoses, Arguments: []any{specialtyID, "2030-01-01T00:00:00+03:00", "2030-04-01T00:00:00+03:00"}}, "monthly_diagnosis_dynamics.sql"},
		{benchmarkQuery{Name: insertAppointments, Write: true, Arguments: []any{patientID, doctorID, writeStart},
			SQL: sqlInsertAppointments}, ""},
	}
	var queries []benchmarkQuery
	for _, candidate := range available {
		query := candidate.query
		if scenario != allScenarios && scenario != query.Name {
			continue
		}
		if candidate.file != "" {
			content, err := os.ReadFile(filepath.Join(directory, candidate.file))
			if err != nil {
				return nil, err
			}
			query.SQL = strings.TrimSuffix(strings.TrimSpace(string(content)), ";")
		}
		queries = append(queries, query)
	}
	return queries, nil
}
