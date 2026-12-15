package dataset

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

var specialtyHeader = []string{"key", "name"}
var doctorHeader = []string{"key", "specialty_key", "license_number", "full_name", "is_active"}
var patientHeader = []string{"key", "medical_record_number", "full_name", "birth_date", "phone"}
var diagnosisHeader = []string{"key", "code", "name"}
var appointmentHeader = []string{
	"key",
	"patient_key",
	"doctor_key",
	"scheduled_at",
	"duration_minutes",
	"status",
	"complaint",
	"diagnosis_key",
	"conclusion",
}
var prescriptionHeader = []string{
	"appointment_key",
	"medication_name",
	"single_dose",
	"dose_unit",
	"times_per_day",
	"duration_days",
	"instructions",
}

func Generate(directory string, count int, seed int64) (Counts, error) {
	if count < 10 || count > 1000000 {
		return Counts{}, fmt.Errorf("count должен быть от 10 до 1000000")
	}
	if entries, err := os.ReadDir(directory); err == nil && len(entries) > 0 {
		return Counts{}, fmt.Errorf("каталог %s не пуст", directory)
	} else if err != nil && !os.IsNotExist(err) {
		return Counts{}, err
	}
	if err := os.MkdirAll(directory, 0755); err != nil {
		return Counts{}, err
	}
	batch := generateBatch(count, seed)
	if err := writeBatch(directory, batch); err != nil {
		return Counts{}, err
	}
	summary := struct {
		Seed   int64  `json:"seed"`
		Counts Counts `json:"counts"`
	}{Seed: seed, Counts: batch.Counts()}
	content, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return Counts{}, err
	}
	if err := os.WriteFile(filepath.Join(directory, "summary.json"), append(content, '\n'), 0644); err != nil {
		return Counts{}, err
	}
	return summary.Counts, nil
}

func generateBatch(count int, seed int64) *Batch {
	random := rand.New(rand.NewSource(seed))
	batch := &Batch{}
	const maxPatients = 2000
	demo := count <= maxPatients
	type visitExample struct {
		code, name, complaint, conclusion string
	}
	examples := []visitExample{
		{"J06.9", "Острая инфекция верхних дыхательных путей", "Кашель и насморк", "Выполнен первичный осмотр"},
		{"I10", "Эссенциальная гипертензия", "Повышенное давление", "Проверен дневник давления"},
		{"G43.0", "Мигрень без ауры", "Приступы головной боли", "Уточнена частота приступов"},
	}
	for index, name := range []string{"Терапия", "Кардиология", "Неврология"} {
		batch.Specialties = append(batch.Specialties, Specialty{Key: fmt.Sprintf("S%d", index+1), Name: name})
		diagnosis := Diagnosis{
			Key:  fmt.Sprintf("D%d", index+1),
			Code: fmt.Sprintf("TEST%02d", index+1),
			Name: fmt.Sprintf("Тестовый диагноз %d", index+1),
		}
		if demo {
			diagnosis.Code = examples[index].code
			diagnosis.Name = examples[index].name
		}
		batch.Diagnoses = append(batch.Diagnoses, diagnosis)
	}
	for index := 1; index <= 11; index++ {
		batch.Doctors = append(batch.Doctors, Doctor{
			Key:          fmt.Sprintf("DR%d", index),
			SpecialtyKey: fmt.Sprintf("S%d", (index-1)%3+1),
			License:      fmt.Sprintf("TEST-D%02d", index),
			Name:         syntheticName(random),
			Active:       index <= 10,
		})
	}
	patientCount := min(count, maxPatients)
	if demo {
		patientCount = min(count, max(60, count*3/5))
	}
	for index := 1; index <= patientCount; index++ {
		birth := time.Date(1960+random.Intn(46), time.Month(1+random.Intn(12)), 1+random.Intn(28), 0, 0, 0, 0, time.UTC)
		batch.Patients = append(batch.Patients, Patient{
			Key:          fmt.Sprintf("P%d", index),
			RecordNumber: fmt.Sprintf("TEST-%06d", index),
			Name:         syntheticName(random),
			BirthDate:    birth.Format("2006-01-02"),
			Phone:        fmt.Sprintf("+7 900 %03d-%02d-%02d", random.Intn(1000), random.Intn(100), random.Intn(100)),
		})
	}
	durations := []int{10, 240, 30, 20, 60, 30}
	offsets := []int{0, 10, 250, 280, 300, 360}
	start := time.Date(2030, 1, 7, 8, 0, 0, 0, time.FixedZone("Europe/Moscow", 3*60*60))
	for index := 0; index < count; index++ {
		day := index / 60
		doctor := index/6%10 + 1
		slot := index % 6
		appointment := Appointment{
			Key:        fmt.Sprintf("A%d", index+1),
			PatientKey: fmt.Sprintf("P%d", index%patientCount+1),
			DoctorKey:  fmt.Sprintf("DR%d", doctor),
			Start:      start.AddDate(0, 0, day).Add(time.Duration(offsets[slot]) * time.Minute),
			Duration:   durations[slot],
			Status:     "completed",
			Complaint:  "Тестовая жалоба",
		}
		diagnosisIndex := index % 3
		conclusion := "Тестовое заключение"
		statusGroup := index % 5
		if demo {
			diagnosisIndex = (doctor - 1) % len(examples)
			appointment.Complaint = examples[diagnosisIndex].complaint
			conclusion = examples[diagnosisIndex].conclusion
			statusGroup = index * 5 / count
		}
		switch statusGroup {
		case 3:
			appointment.Status = "cancelled"
		case 4:
			appointment.Status = "scheduled"
		}
		if appointment.Status == "completed" {
			appointment.DiagnosisKey = batch.Diagnoses[diagnosisIndex].Key
			appointment.Conclusion = conclusion
			if index%2 == 1 {
				batch.Prescriptions = append(batch.Prescriptions, Prescription{
					AppointmentKey: appointment.Key,
					Medication:     "Тестовый препарат",
					Dose:           1,
					Unit:           "мг",
					TimesPerDay:    2,
					Days:           5,
					Instructions:   "Тестовое назначение",
				})
			}
		}
		batch.Appointments = append(batch.Appointments, appointment)
	}
	return batch
}

func syntheticName(random *rand.Rand) string {
	first := []string{"Алексей", "Иван", "Михаил", "Андрей", "Сергей", "Дмитрий"}
	last := []string{"Иванов", "Петров", "Смирнов", "Соколов", "Волков", "Орлов"}
	return last[random.Intn(len(last))] + " " + first[random.Intn(len(first))]
}

func writeCSV(directory, name string, header []string, rows [][]string) error {
	file, err := os.Create(filepath.Join(directory, name))
	if err != nil {
		return err
	}
	writer := csv.NewWriter(file)
	if err := writer.Write(header); err != nil {
		file.Close()
		return err
	}
	if err := writer.WriteAll(rows); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

func writeBatch(directory string, batch *Batch) error {
	rows := make([][]string, 0, len(batch.Specialties))
	for _, item := range batch.Specialties {
		rows = append(rows, []string{item.Key, item.Name})
	}
	if err := writeCSV(directory, "specialties.csv", specialtyHeader, rows); err != nil {
		return err
	}
	rows = nil
	for _, item := range batch.Doctors {
		rows = append(rows, []string{item.Key, item.SpecialtyKey, item.License, item.Name, strconv.FormatBool(item.Active)})
	}
	if err := writeCSV(directory, "doctors.csv", doctorHeader, rows); err != nil {
		return err
	}
	rows = nil
	for _, item := range batch.Patients {
		rows = append(rows, []string{item.Key, item.RecordNumber, item.Name, item.BirthDate, item.Phone})
	}
	if err := writeCSV(directory, "patients.csv", patientHeader, rows); err != nil {
		return err
	}
	rows = nil
	for _, item := range batch.Diagnoses {
		rows = append(rows, []string{item.Key, item.Code, item.Name})
	}
	if err := writeCSV(directory, "diagnoses.csv", diagnosisHeader, rows); err != nil {
		return err
	}
	rows = nil
	for _, item := range batch.Appointments {
		rows = append(rows, []string{
			item.Key,
			item.PatientKey,
			item.DoctorKey,
			item.Start.Format(time.RFC3339),
			strconv.Itoa(item.Duration),
			item.Status,
			item.Complaint,
			item.DiagnosisKey,
			item.Conclusion,
		})
	}
	if err := writeCSV(directory, "appointments.csv", appointmentHeader, rows); err != nil {
		return err
	}
	rows = nil
	for _, item := range batch.Prescriptions {
		rows = append(rows, []string{
			item.AppointmentKey,
			item.Medication,
			strconv.FormatFloat(item.Dose, 'f', 2, 64),
			item.Unit,
			strconv.Itoa(item.TimesPerDay),
			strconv.Itoa(item.Days),
			item.Instructions,
		})
	}
	return writeCSV(directory, "prescriptions.csv", prescriptionHeader, rows)
}
