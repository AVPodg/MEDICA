package validation

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const MaximumID int64 = 9007199254740991

var offsetPattern = regexp.MustCompile(`(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)
var Moscow = time.FixedZone("Europe/Moscow", 3*60*60)

func ValidTimestamp(value string) bool {
	if strings.Contains(value, ",") || !offsetPattern.MatchString(value) {
		return false
	}
	_, err := time.Parse(time.RFC3339, value)
	return err == nil
}

func ValidOptionalText(value string, maximumLength int) bool {
	if strings.ContainsRune(value, 0) || !utf8.ValidString(value) {
		return false
	}
	return maximumLength == 0 || utf8.RuneCountInString(value) <= maximumLength
}

func ValidRequiredText(value string, maximumLength int) bool {
	return strings.TrimSpace(value) != "" && ValidOptionalText(value, maximumLength)
}

func ValidBirthDate(value string) bool {
	date, err := time.Parse("2006-01-02", value)
	if err != nil || date.Year() < 1 {
		return false
	}
	return value <= time.Now().In(Moscow).Format("2006-01-02")
}
