package model

import "time"

const (
	MinimumVisitDuration       = 10 * time.Minute
	MaximumVisitDuration       = 240 * time.Minute
	DefaultPageLimit           = 20
	MaximumPageLimit           = 100
	MaximumRecordNumberLength  = 20
	MaximumLicenseNumberLength = 30
	MaximumPhoneLength         = 20
	MinimumTimesPerDay         = 1
	MaximumTimesPerDay         = 12
	MinimumPrescriptionDays    = 1
	MaximumPrescriptionDays    = 365
)
