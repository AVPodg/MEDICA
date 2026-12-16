package service

import "github.com/AVPodg/MEDICA/api/internal/model"

var reportDefinitions = map[model.ReportName]model.ReportDefinition{
	model.ReportDoctorSchedule: {
		Required: []string{"doctorId", "from", "to"},
		Optional: []string{},
	},
	model.ReportPatientHistory: {
		Required: []string{"patientId"},
		Optional: []string{},
	},
	model.ReportWithoutBooking: {
		Required: []string{"asOf"},
		Optional: []string{},
	},
	model.ReportWithoutConclusion: {
		Required: []string{},
		Optional: []string{},
	},
	model.ReportFrequentDiagnoses: {
		Required: []string{"specialtyId", "from", "to"},
		Optional: []string{"minimum"},
	},
	model.ReportPrescriptions: {
		Required: []string{"specialtyId", "from", "to", "medication"},
		Optional: []string{},
	},
	model.ReportWeeklyWorkload: {
		Required: []string{"specialtyId", "from", "to"},
		Optional: []string{},
	},
	model.ReportMonthlyDiagnoses: {
		Required: []string{"specialtyId", "from", "to"},
		Optional: []string{},
	},
}

func LookupReport(name model.ReportName) (model.ReportDefinition, bool) {
	definition, exists := reportDefinitions[name]
	return definition, exists
}
