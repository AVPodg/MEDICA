package dto

import (
	"errors"
	"testing"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

func TestHTTPTimeRoundTripPreservesInstantAndMinuteDuration(t *testing.T) {
	input := BookingRequest{PatientID: 1, DoctorID: 2, ScheduledAt: "2030-01-07T23:30:00.123456-05:00", Duration: 30}
	command, err := input.Model()
	if err != nil {
		t.Fatal(err)
	}
	expected := time.Date(2030, 1, 8, 4, 30, 0, 123456000, time.UTC)
	if !command.ScheduledAt.Equal(expected) || command.Duration != 30*time.Minute {
		t.Fatal(command)
	}
	output := AppointmentResponse(model.Appointment{ScheduledAt: command.ScheduledAt, Duration: command.Duration})
	if output.ScheduledAt != "2030-01-08T07:30:00.123456+03:00" || output.Duration != 30 {
		t.Fatal(output)
	}
}

func TestCalendarDateAndPatchPresenceArePreserved(t *testing.T) {
	birth, phone := "2000-02-29", ""
	input, err := (PatientInput{BirthDate: &birth, Phone: &phone}).Model()
	if err != nil {
		t.Fatal(err)
	}
	if input.BirthDate == nil || input.Phone == nil || input.RecordNumber != nil {
		t.Fatal(input)
	}
	output := PatientResponse(model.Patient{BirthDate: *input.BirthDate})
	if output.BirthDate != birth {
		t.Fatal(output)
	}
	for _, text := range []string{"2030-02-30", "2000-02-29T00:00:00Z", "0000-01-01"} {
		_, err := ParseDate(text, "birthDate")
		var invalid *model.ValidationError
		if !errors.As(err, &invalid) || invalid.Field != "birthDate" {
			t.Fatalf("%s: %v", text, err)
		}
	}
}

func TestHTTPTimeRejectsInvalidOffsetsAndDurationOverflow(t *testing.T) {
	for _, text := range []string{"2030-01-07T10:00:00", "2030-01-07T10:00:00+24:00", "2030-01-07T10:00:00,1Z"} {
		if _, err := ParseTimestamp(text, "scheduledAt"); err == nil {
			t.Fatalf("accepted %s", text)
		}
	}
	_, err := (BookingRequest{ScheduledAt: "2030-01-07T10:00:00Z", Duration: int(^uint(0) >> 1)}).Model()
	var invalid *model.ValidationError
	if !errors.As(err, &invalid) || invalid.Field != "duration" {
		t.Fatal(err)
	}
}
