package model

type ReportName string

const (
	ReportDoctorSchedule    ReportName = "doctor-schedule"
	ReportPatientHistory    ReportName = "patient-history"
	ReportWithoutBooking    ReportName = "without-booking"
	ReportWithoutConclusion ReportName = "without-conclusion"
	ReportFrequentDiagnoses ReportName = "frequent-diagnoses"
	ReportPrescriptions     ReportName = "prescriptions"
	ReportWeeklyWorkload    ReportName = "weekly-workload"
	ReportMonthlyDiagnoses  ReportName = "monthly-diagnoses"
)
