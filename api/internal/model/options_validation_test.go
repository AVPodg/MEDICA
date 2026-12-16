package model

import (
	"testing"
	"time"
)

func TestAppointmentPeriodPresence(t *testing.T) {
	start, end := time.Time{}, time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		from, to *time.Time
		want     string
	}{
		{nil, nil, ""}, {&start, &end, ""}, {nil, &end, "from"}, {&start, nil, "from"}, {&end, &start, "to"}, {&start, &start, "to"},
	} {
		options := AppointmentOptions{Page: ListOptions{Limit: 1}, From: tc.from, To: tc.to}
		if got := options.Validate(); got != tc.want {
			t.Errorf("%v..%v: got %q want %q", tc.from, tc.to, got, tc.want)
		}
	}
}
