package reports

type Definition struct {
	File     string
	Columns  []string
	Order    string
	Required []string
	Optional []string
}

var reportDefinitions = map[string]Definition{
	"doctor-schedule": {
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
		Order:    "scheduled_at, appointment_id",
		Required: []string{"doctorId", "from", "to"},
		Optional: []string{},
	},
	"patient-history": {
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
		Order:    "scheduled_at DESC, appointment_id DESC",
		Required: []string{"patientId"},
		Optional: []string{},
	},
	"without-booking": {
		File: "patients_without_upcoming_appointments.sql",
		Columns: []string{
			"patientId",
			"recordNumber",
			"fullName",
		},
		Order:    "patient_id",
		Required: []string{"asOf"},
		Optional: []string{},
	},
	"without-conclusion": {
		File: "completed_appointments_without_conclusion.sql",
		Columns: []string{
			"appointmentId",
			"patientId",
			"doctorId",
			"scheduledAt",
		},
		Order:    "scheduled_at DESC, appointment_id DESC",
		Required: []string{},
		Optional: []string{},
	},
	"frequent-diagnoses": {
		File: "frequent_primary_diagnoses.sql",
		Columns: []string{
			"diagnosisId",
			"code",
			"name",
			"visitCount",
		},
		Order:    "visit_count DESC, code, diagnosis_id",
		Required: []string{"specialtyId", "from", "to"},
		Optional: []string{"minimum"},
	},
	"prescriptions": {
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
		Order:    "scheduled_at, prescription_id",
		Required: []string{"specialtyId", "from", "to", "medication"},
		Optional: []string{},
	},
	"weekly-workload": {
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
		Order:    "week_start, workload_rank, doctor_id",
		Required: []string{"specialtyId", "from", "to"},
		Optional: []string{},
	},
	"monthly-diagnoses": {
		File: "monthly_diagnosis_dynamics.sql",
		Columns: []string{
			"monthStart",
			"diagnosisId",
			"diagnosisCode",
			"diagnosisName",
			"visitCount",
			"visitCountChange",
		},
		Order:    "diagnosis_code, diagnosis_id, month_start",
		Required: []string{"specialtyId", "from", "to"},
		Optional: []string{},
	},
}

func Lookup(name string) (Definition, bool) {
	definition, exists := reportDefinitions[name]
	return definition, exists
}
