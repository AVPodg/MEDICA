package validation

import (
	"strings"
	"time"
	"unicode/utf8"
)

const MaximumID int64 = 9007199254740991

var Moscow = time.FixedZone("Europe/Moscow", 3*60*60)

func ValidOptionalText(value string, maximumLength int) bool {
	if strings.ContainsRune(value, 0) || !utf8.ValidString(value) {
		return false
	}
	return maximumLength == 0 || utf8.RuneCountInString(value) <= maximumLength
}

func ValidRequiredText(value string, maximumLength int) bool {
	return strings.TrimSpace(value) != "" && ValidOptionalText(value, maximumLength)
}
