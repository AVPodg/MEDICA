package dto

import (
	"regexp"
	"strings"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

var timestampOffsetPattern = regexp.MustCompile(`(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

func ParseTimestamp(value, field string) (time.Time, error) {
	if strings.Contains(value, ",") || !timestampOffsetPattern.MatchString(value) {
		return time.Time{}, &model.ValidationError{Field: field}
	}
	moment, err := time.Parse(time.RFC3339, value)
	if err != nil || moment.Year() < 1 || moment.Year() > 9999 {
		return time.Time{}, &model.ValidationError{Field: field}
	}
	return moment.UTC(), nil
}
func ParseDate(value, field string) (model.Date, error) {
	date, err := time.Parse(time.DateOnly, value)
	if err != nil || date.Year() < 1 || date.Year() > 9999 {
		return model.Date{}, &model.ValidationError{Field: field}
	}
	return model.DateFromTime(date), nil
}
func visitValues(start string, minutes int) (time.Time, time.Duration, error) {
	moment, err := ParseTimestamp(start, "scheduledAt")
	if err != nil {
		return time.Time{}, 0, err
	}
	// Validate before multiplication so arbitrary JSON integers cannot overflow a duration.
	if minutes < int(model.MinimumVisitDuration/time.Minute) || minutes > int(model.MaximumVisitDuration/time.Minute) {
		return time.Time{}, 0, &model.ValidationError{Field: "duration"}
	}
	return moment, time.Duration(minutes) * time.Minute, nil
}
