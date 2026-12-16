package model

import (
	"strings"

	"github.com/AVPodg/MEDICA/api/internal/validation"
)

func ValidateID(id int64, field string) string {
	if id < 1 || id > validation.MaximumID {
		return field
	}
	return ""
}
func (options ListOptions) Validate() string {
	if options.Limit < 1 || options.Limit > MaximumPageLimit {
		return "limit"
	}
	if options.Offset < 0 {
		return "offset"
	}
	if !validation.ValidOptionalText(options.Search, 0) {
		return "search"
	}
	if options.RecordNumber != nil && !validation.ValidOptionalText(*options.RecordNumber, 0) {
		return "recordNumber"
	}
	if options.Code != nil && !validation.ValidOptionalText(*options.Code, 0) {
		return "code"
	}
	if options.SpecialtyID != nil {
		return ValidateID(*options.SpecialtyID, "specialtyId")
	}
	return ""
}
func (options AppointmentOptions) Validate() string {
	if field := options.Page.Validate(); field != "" {
		return field
	}
	for _, id := range []struct {
		value *int64
		field string
	}{{options.PatientID, "patientId"}, {options.DoctorID, "doctorId"}} {
		if id.value != nil {
			if field := ValidateID(*id.value, id.field); field != "" {
				return field
			}
		}
	}
	sort := strings.TrimPrefix(options.Page.Sort, "-")
	if sort != "" && sort != "id" && sort != "scheduledAt" {
		return "sort"
	}
	if options.Status != "" && !options.Status.Valid() {
		return "status"
	}
	if (options.From == nil) != (options.To == nil) {
		return "from"
	}
	if options.From != nil && (options.From.IsZero() || options.To.IsZero() || !options.From.Before(*options.To)) {
		return "to"
	}
	return ""
}
