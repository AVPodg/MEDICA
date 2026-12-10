package directory

import (
	"cmp"
	"context"
	"math"
	"sort"
	"strings"
	"time"
)

func copyAppointment(appointment Appointment) Appointment {
	if appointment.Result == nil {
		return appointment
	}
	result := *appointment.Result
	if result.Conclusion != nil {
		conclusion := *result.Conclusion
		result.Conclusion = &conclusion
	}
	result.Diagnoses = append([]VisitDiagnosis{}, result.Diagnoses...)
	result.Prescriptions = append([]Prescription{}, result.Prescriptions...)
	appointment.Result = &result
	return appointment
}

func (store *MemoryStore) GetAppointment(_ context.Context, id int64) (Appointment, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	appointment, exists := store.appointments[id]
	if !exists {
		return Appointment{}, ErrNotFound
	}
	return copyAppointment(appointment), nil
}

func (store *MemoryStore) CloseVisit(_ context.Context, id int64, input CloseVisitRequest) (Appointment, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	appointment, exists := store.appointments[id]
	if !exists {
		return Appointment{}, ErrNotFound
	}
	if appointment.Status != "scheduled" {
		return Appointment{}, ErrInvalidStatus
	}
	for _, diagnosis := range input.Diagnoses {
		if _, exists := store.diagnoses[diagnosis.DiagnosisID]; !exists {
			return Appointment{}, ErrNotFound
		}
	}
	result := &ClinicalResult{Conclusion: &input.Conclusion, Diagnoses: append([]VisitDiagnosis{}, input.Diagnoses...), Prescriptions: append([]Prescription{}, input.Prescriptions...)}
	sort.Slice(result.Diagnoses, func(i, j int) bool { return result.Diagnoses[i].DiagnosisID < result.Diagnoses[j].DiagnosisID })
	for index := range result.Prescriptions {
		result.Prescriptions[index].Dose = math.Round(result.Prescriptions[index].Dose*100) / 100
	}
	appointment.Status = "completed"
	appointment.Result = result
	store.appointments[id] = appointment
	return copyAppointment(appointment), nil
}

func (store *MemoryStore) ListAppointments(_ context.Context, options AppointmentOptions) (Page[Appointment], error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	if options.PatientID != nil {
		if _, exists := store.patients[*options.PatientID]; !exists {
			return Page[Appointment]{}, ErrNotFound
		}
	}
	if options.DoctorID != nil {
		if _, exists := store.doctors[*options.DoctorID]; !exists {
			return Page[Appointment]{}, ErrNotFound
		}
	}
	items := []Appointment{}
	for _, appointment := range store.appointments {
		if options.PatientID != nil && appointment.PatientID != *options.PatientID {
			continue
		}
		if options.DoctorID != nil && appointment.DoctorID != *options.DoctorID {
			continue
		}
		if options.Status != "" && appointment.Status != options.Status {
			continue
		}
		start, _ := time.Parse(time.RFC3339, appointment.ScheduledAt)
		if options.From != nil && (start.Before(*options.From) || !start.Before(*options.To)) {
			continue
		}
		items = append(items, copyAppointment(appointment))
	}
	return memoryPage(items, options.Page, compareAppointments), nil
}

func compareAppointments(left, right Appointment, sortField string) int {
	comparison := cmp.Compare(left.ID, right.ID)
	if strings.TrimPrefix(sortField, "-") == "scheduledAt" {
		leftTime, _ := time.Parse(time.RFC3339, left.ScheduledAt)
		rightTime, _ := time.Parse(time.RFC3339, right.ScheduledAt)
		comparison = leftTime.Compare(rightTime)
	}
	if comparison == 0 {
		return cmp.Compare(left.ID, right.ID)
	}
	if strings.HasPrefix(sortField, "-") {
		return -comparison
	}
	return comparison
}
