package repository

import "github.com/AVPodg/MEDICA/api/internal/model"

type reportDefinition struct {
	File    string
	Columns []string
}

var reportDefinitions = map[model.ReportName]reportDefinition{
	model.ReportDoctorSchedule: {
		File: "doctor_schedule.sql",
		Columns: []string{
			"appointmentId",
			"doctorId",
			"doctorName",
			"patientId",
			"patientName",
			"scheduledAt",
			"duration",
			"status",
		},
	},
	model.ReportPatientHistory: {
		File: "patient_visit_history.sql",
		Columns: []string{
			"appointmentId",
			"patientId",
			"doctorId",
			"doctorName",
			"scheduledAt",
			"duration",
			"status",
			"conclusion",
			"primaryDiagnosisCode",
			"primaryDiagnosisName",
		},
	},
	model.ReportWithoutBooking: {
		File: "patients_without_upcoming_appointments.sql",
		Columns: []string{
			"patientId",
			"recordNumber",
			"fullName",
		},
	},
	model.ReportWithoutConclusion: {
		File: "completed_appointments_without_conclusion.sql",
		Columns: []string{
			"appointmentId",
			"patientId",
			"doctorId",
			"scheduledAt",
		},
	},
	model.ReportFrequentDiagnoses: {
		File: "frequent_primary_diagnoses.sql",
		Columns: []string{
			"diagnosisId",
			"code",
			"name",
			"visitCount",
		},
	},
	model.ReportPrescriptions: {
		File: "prescriptions_by_period.sql",
		Columns: []string{
			"prescriptionId",
			"appointmentId",
			"patientId",
			"doctorId",
			"doctorName",
			"specialtyId",
			"scheduledAt",
			"medication",
			"dose",
			"unit",
			"timesPerDay",
			"days",
			"instructions",
		},
	},
	model.ReportWeeklyWorkload: {
		File: "weekly_doctor_workload.sql",
		Columns: []string{
			"weekStart",
			"doctorId",
			"doctorName",
			"specialtyId",
			"specialtyName",
			"totalAppointments",
			"completedAppointments",
			"cancelledAppointments",
			"cancellationRate",
			"bookedMinutes",
			"workloadRank",
		},
	},
	model.ReportMonthlyDiagnoses: {
		File: "monthly_diagnosis_dynamics.sql",
		Columns: []string{
			"monthStart",
			"diagnosisId",
			"diagnosisCode",
			"diagnosisName",
			"visitCount",
			"visitCountChange",
		},
	},
}
