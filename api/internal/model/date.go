package model

import "time"

// Date stores a calendar date independently of a time zone.
type Date struct {
	year  int
	month time.Month
	day   int
}

func DateFromTime(value time.Time) Date {
	year, month, day := value.Date()
	return Date{year: year, month: month, day: day}
}
func (date Date) Valid() bool {
	if date.year < 1 || date.year > 9999 {
		return false
	}
	value := date.Time()
	return value.Year() == date.year && value.Month() == date.month && value.Day() == date.day
}
func (date Date) Time() time.Time {
	return time.Date(date.year, date.month, date.day, 0, 0, 0, 0, time.UTC)
}
func (date Date) After(other Date) bool { return date.Time().After(other.Time()) }
