package dataset

import (
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

func required(source Source, field, value string, maximum int) error {
	if strings.TrimSpace(value) == "" {
		return source.Error(field, "обязательное поле пусто")
	}
	if maximum > 0 && utf8.RuneCountInString(value) > maximum {
		return source.Error(field, "превышена допустимая длина")
	}
	return nil
}

func unique(source Source, field, value string, seen map[string]bool) error {
	if err := required(source, field, value, 0); err != nil {
		return err
	}
	if seen[value] {
		return source.Error(field, "повтор внутри файла: "+value)
	}
	seen[value] = true
	return nil
}

func (batch *Batch) Validate() error {
	specialtyKeys, specialtyNames := map[string]bool{}, map[string]bool{}
	for _, item := range batch.Specialties {
		if err := unique(item.Source, "key", item.Key, specialtyKeys); err != nil {
			return err
		}
		if err := unique(item.Source, "name", item.Name, specialtyNames); err != nil {
			return err
		}
	}
	doctorKeys, licenses := map[string]bool{}, map[string]bool{}
	activeDoctors := map[string]bool{}
	for _, item := range batch.Doctors {
		if err := unique(item.Source, "key", item.Key, doctorKeys); err != nil {
			return err
		}
		if err := unique(item.Source, "license_number", item.License, licenses); err != nil {
			return err
		}
		if err := required(item.Source, "license_number", item.License, 30); err != nil {
			return err
		}
		if err := required(item.Source, "full_name", item.Name, 0); err != nil {
			return err
		}
		if !specialtyKeys[item.SpecialtyKey] {
			return item.Error("specialty_key", "нет такой специальности в партии")
		}
		activeDoctors[item.Key] = item.Active
	}
	patientKeys, records := map[string]bool{}, map[string]bool{}
	today := time.Now().In(time.FixedZone("Europe/Moscow", 3*60*60)).Format("2006-01-02")
	for _, item := range batch.Patients {
		if err := unique(item.Source, "key", item.Key, patientKeys); err != nil {
			return err
		}
		if err := unique(item.Source, "medical_record_number", item.RecordNumber, records); err != nil {
			return err
		}
		if err := required(item.Source, "medical_record_number", item.RecordNumber, 20); err != nil {
			return err
		}
		if err := required(item.Source, "full_name", item.Name, 0); err != nil {
			return err
		}
		date, err := time.Parse("2006-01-02", item.BirthDate)
		if err != nil || date.Year() < 1 || item.BirthDate > today {
			return item.Error("birth_date", "нужна существующая дата YYYY-MM-DD не позднее сегодняшней")
		}
		if utf8.RuneCountInString(item.Phone) > 20 {
			return item.Error("phone", "допустимо до 20 символов")
		}
	}
	diagnosisKeys, codes := map[string]bool{}, map[string]bool{}
	for _, item := range batch.Diagnoses {
		if err := unique(item.Source, "key", item.Key, diagnosisKeys); err != nil {
			return err
		}
		if err := unique(item.Source, "code", item.Code, codes); err != nil {
			return err
		}
		if err := required(item.Source, "code", item.Code, 12); err != nil {
			return err
		}
		if err := required(item.Source, "name", item.Name, 0); err != nil {
			return err
		}
	}
	appointmentKeys := map[string]bool{}
	completed := map[string]bool{}
	for _, item := range batch.Appointments {
		if err := unique(item.Source, "key", item.Key, appointmentKeys); err != nil {
			return err
		}
		if !patientKeys[item.PatientKey] {
			return item.Error("patient_key", "нет такого пациента в партии")
		}
		if !doctorKeys[item.DoctorKey] {
			return item.Error("doctor_key", "нет такого врача в партии")
		}
		if !activeDoctors[item.DoctorKey] {
			return item.Error("doctor_key", "врач неактивен")
		}
		if item.Start.IsZero() || item.Start.Year() < 1 {
			return item.Error("scheduled_at", "неверное время")
		}
		if item.Duration < 10 || item.Duration > 240 {
			return item.Error("duration_minutes", "допустимы значения от 10 до 240")
		}
		switch item.Status {
		case "completed":
			if !diagnosisKeys[item.DiagnosisKey] {
				return item.Error("diagnosis_key", "нет такого диагноза в партии")
			}
			if err := required(item.Source, "conclusion", item.Conclusion, 0); err != nil {
				return err
			}
			completed[item.Key] = true
		case "scheduled", "cancelled":
			if item.DiagnosisKey != "" || item.Conclusion != "" {
				return item.Error("status", "клинические поля разрешены только для completed")
			}
		default:
			return item.Error("status", "допустимы scheduled, completed и cancelled")
		}
	}
	for _, item := range batch.Prescriptions {
		if !appointmentKeys[item.AppointmentKey] {
			return item.Error("appointment_key", "нет такого приёма в партии")
		}
		if !completed[item.AppointmentKey] {
			return item.Error("appointment_key", "назначение относится к незавершённому приёму")
		}
		if err := required(item.Source, "medication_name", item.Medication, 0); err != nil {
			return err
		}
		if err := required(item.Source, "dose_unit", item.Unit, 0); err != nil {
			return err
		}
		if math.IsNaN(item.Dose) || math.IsInf(item.Dose, 0) || item.Dose < 0.01 || item.Dose > 999999.99 {
			return item.Error("single_dose", "допустима положительная доза от 0.01 до 999999.99")
		}
		if item.TimesPerDay < 1 || item.TimesPerDay > 12 {
			return item.Error("times_per_day", "допустимы значения от 1 до 12")
		}
		if item.Days < 1 || item.Days > 365 {
			return item.Error("duration_days", "допустимы значения от 1 до 365")
		}
	}
	return nil
}
