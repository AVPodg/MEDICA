package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMissingCommand(t *testing.T) {
	if err := run(t.Context(), nil); err == nil || !strings.Contains(err.Error(), "generate") {
		t.Fatalf("expected CLI usage, got %v", err)
	}
}

func TestGenerateReproducibly(t *testing.T) {
	first, second := filepath.Join(t.TempDir(), "first"), filepath.Join(t.TempDir(), "second")
	if _, err := Generate(first, 1000, 42); err != nil {
		t.Fatal(err)
	}
	if _, err := Generate(second, 1000, 42); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(first)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		left, _ := os.ReadFile(filepath.Join(first, file.Name()))
		right, _ := os.ReadFile(filepath.Join(second, file.Name()))
		if !bytes.Equal(left, right) {
			t.Fatal("files differ:", file.Name())
		}
	}
	batch, err := Read(first)
	if err != nil {
		t.Fatal(err)
	}
	if batch.Counts().OperationalRows() < 1000 || len(batch.Appointments) != 1000 {
		t.Fatal(batch.Counts())
	}
	previous := batch.Appointments[200]
	followUp := batch.Appointments[800]
	if previous.Status != "completed" || followUp.Status != "scheduled" || previous.PatientKey != followUp.PatientKey || !previous.Start.Before(followUp.Start) {
		t.Fatal("expected a return visit after a completed appointment")
	}
	changed := filepath.Join(t.TempDir(), "changed")
	if _, err := Generate(changed, 1000, 43); err != nil {
		t.Fatal(err)
	}
	left, _ := os.ReadFile(filepath.Join(first, "patients.csv"))
	right, _ := os.ReadFile(filepath.Join(changed, "patients.csv"))
	if bytes.Equal(left, right) {
		t.Fatal("seed did not change patients")
	}
}

func TestLargeGeneratedDataset(t *testing.T) {
	if os.Getenv("MEDICA_TEST_LARGE") != "1" {
		t.Skip("set MEDICA_TEST_LARGE=1")
	}
	directory := filepath.Join(t.TempDir(), "large")
	if _, err := Generate(directory, 100000, 42); err != nil {
		t.Fatal(err)
	}
	batch, err := Read(directory)
	if err != nil {
		t.Fatal(err)
	}
	if len(batch.Appointments) != 100000 || batch.Counts().OperationalRows() < 100000 {
		t.Fatal(batch.Counts())
	}
	doctorEnd, patientEnd := map[string]time.Time{}, map[string]time.Time{}
	statuses := map[string]bool{}
	durations := map[int]bool{}
	adjacent := false
	for _, appointment := range batch.Appointments {
		if appointment.Start.Before(doctorEnd[appointment.DoctorKey]) || appointment.Start.Before(patientEnd[appointment.PatientKey]) {
			t.Fatal("overlapping generated intervals", appointment.Key)
		}
		if appointment.Start.Equal(doctorEnd[appointment.DoctorKey]) {
			adjacent = true
		}
		end := appointment.Start.Add(time.Duration(appointment.Duration) * time.Minute)
		doctorEnd[appointment.DoctorKey] = end
		patientEnd[appointment.PatientKey] = end
		statuses[appointment.Status] = true
		durations[appointment.Duration] = true
	}
	if !adjacent || !durations[10] || !durations[240] || len(statuses) != 3 {
		t.Fatal("missing boundary scenarios")
	}
	if batch.Counts().Prescriptions >= batch.Counts().Conclusions {
		t.Fatal("missing visits without prescriptions")
	}
}
