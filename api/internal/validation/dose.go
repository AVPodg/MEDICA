package validation

import "math"

func ValidDose(dose float64) bool {
	return dose >= 0.01 && dose <= 999999.99 && math.Round(dose*100)/100 == dose
}
