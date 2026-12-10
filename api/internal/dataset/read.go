package dataset

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type csvRow struct {
	Source
	Fields []string
}

func readCSV(directory, name string, header []string) ([]csvRow, error) {
	filename := filepath.Join(directory, name)
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	reader := csv.NewReader(file)
	actualHeader, err := reader.Read()
	if err != nil {
		return nil, Source{File: filename, Line: 1}.Error("заголовок", err.Error())
	}
	if !slices.Equal(actualHeader, header) {
		return nil, Source{File: filename, Line: 1}.Error("заголовок", fmt.Sprintf("ожидался %v", header))
	}
	rows := []csvRow{}
	for {
		fields, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			line := 1
			var parseError *csv.ParseError
			if errors.As(err, &parseError) {
				line = parseError.StartLine
			}
			return nil, Source{File: filename, Line: line}.Error("CSV", err.Error())
		}
		line, _ := reader.FieldPos(0)
		source := Source{File: filename, Line: line}
		for index, value := range fields {
			if !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
				return nil, source.Error(header[index], "ожидался текст UTF-8 без нулевых символов")
			}
		}
		rows = append(rows, csvRow{Source: source, Fields: fields})
	}
	return rows, nil
}

func Read(directory string) (*Batch, error) {
	batch := &Batch{}
	var err error
	batch.Specialties, err = readSpecialties(directory)
	if err != nil {
		return nil, err
	}
	batch.Doctors, err = readDoctors(directory)
	if err != nil {
		return nil, err
	}
	batch.Patients, err = readPatients(directory)
	if err != nil {
		return nil, err
	}
	batch.Diagnoses, err = readDiagnoses(directory)
	if err != nil {
		return nil, err
	}
	batch.Appointments, err = readAppointments(directory)
	if err != nil {
		return nil, err
	}
	batch.Prescriptions, err = readPrescriptions(directory)
	if err != nil {
		return nil, err
	}
	if err := batch.Validate(); err != nil {
		return nil, err
	}
	return batch, nil
}

func readSpecialties(directory string) ([]Specialty, error) {
	rows, err := readCSV(directory, "specialties.csv", specialtyHeader)
	if err != nil {
		return nil, err
	}
	items := make([]Specialty, 0, len(rows))
	for _, row := range rows {
		items = append(items, Specialty{Source: row.Source, Key: row.Fields[0], Name: row.Fields[1]})
	}
	return items, nil
}

func readDoctors(directory string) ([]Doctor, error) {
	rows, err := readCSV(directory, "doctors.csv", doctorHeader)
	if err != nil {
		return nil, err
	}
	items := make([]Doctor, 0, len(rows))
	for _, row := range rows {
		if row.Fields[4] != "true" && row.Fields[4] != "false" {
			return nil, row.Error("is_active", "допустимы true или false")
		}
		items = append(items, Doctor{
			Source:       row.Source,
			Key:          row.Fields[0],
			SpecialtyKey: row.Fields[1],
			License:      row.Fields[2],
			Name:         row.Fields[3],
			Active:       row.Fields[4] == "true",
		})
	}
	return items, nil
}

func readPatients(directory string) ([]Patient, error) {
	rows, err := readCSV(directory, "patients.csv", patientHeader)
	if err != nil {
		return nil, err
	}
	items := make([]Patient, 0, len(rows))
	for _, row := range rows {
		items = append(items, Patient{
			Source:       row.Source,
			Key:          row.Fields[0],
			RecordNumber: row.Fields[1],
			Name:         row.Fields[2],
			BirthDate:    row.Fields[3],
			Phone:        row.Fields[4],
		})
	}
	return items, nil
}

func readDiagnoses(directory string) ([]Diagnosis, error) {
	rows, err := readCSV(directory, "diagnoses.csv", diagnosisHeader)
	if err != nil {
		return nil, err
	}
	items := make([]Diagnosis, 0, len(rows))
	for _, row := range rows {
		items = append(items, Diagnosis{Source: row.Source, Key: row.Fields[0], Code: row.Fields[1], Name: row.Fields[2]})
	}
	return items, nil
}

func readAppointments(directory string) ([]Appointment, error) {
	rows, err := readCSV(directory, "appointments.csv", appointmentHeader)
	if err != nil {
		return nil, err
	}
	items := make([]Appointment, 0, len(rows))
	for _, row := range rows {
		start, err := time.Parse(time.RFC3339, row.Fields[3])
		if err != nil || strings.Contains(row.Fields[3], ",") {
			return nil, row.Error("scheduled_at", "нужно время RFC 3339 со смещением или Z")
		}
		duration, err := strconv.Atoi(row.Fields[4])
		if err != nil {
			return nil, row.Error("duration_minutes", "нужно целое число")
		}
		items = append(items, Appointment{
			Source:       row.Source,
			Key:          row.Fields[0],
			PatientKey:   row.Fields[1],
			DoctorKey:    row.Fields[2],
			Start:        start,
			Duration:     duration,
			Status:       row.Fields[5],
			Complaint:    row.Fields[6],
			DiagnosisKey: row.Fields[7],
			Conclusion:   row.Fields[8],
		})
	}
	return items, nil
}

func readPrescriptions(directory string) ([]Prescription, error) {
	rows, err := readCSV(directory, "prescriptions.csv", prescriptionHeader)
	if err != nil {
		return nil, err
	}
	items := make([]Prescription, 0, len(rows))
	for _, row := range rows {
		dose, err := strconv.ParseFloat(row.Fields[2], 64)
		if err != nil {
			return nil, row.Error("single_dose", "нужно число с точкой")
		}
		times, err := strconv.Atoi(row.Fields[4])
		if err != nil {
			return nil, row.Error("times_per_day", "нужно целое число")
		}
		days, err := strconv.Atoi(row.Fields[5])
		if err != nil {
			return nil, row.Error("duration_days", "нужно целое число")
		}
		items = append(items, Prescription{
			Source:         row.Source,
			AppointmentKey: row.Fields[0],
			Medication:     row.Fields[1],
			Dose:           dose,
			Unit:           row.Fields[3],
			TimesPerDay:    times,
			Days:           days,
			Instructions:   row.Fields[6],
		})
	}
	return items, nil
}
