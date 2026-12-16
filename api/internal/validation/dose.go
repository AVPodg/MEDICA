package validation

import "math"

const (
	MinimumDose = 0.01
	MaximumDose = 999999.99
	doseScale   = 100
)

func ValidDose(dose float64) bool {
	return dose >= MinimumDose && dose <= MaximumDose && math.Round(dose*doseScale)/doseScale == dose
}
