package storage

import (
	"cmp"
	"context"
	"sort"
	"strings"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/appointments"
	"github.com/AVPodg/MEDICA/api/internal/model"
)

func copyAppointment(appointment appointments.Appointment) appointments.Appointment {
	if appointment.Result == nil {
		return appointment
	}
	result := *appointment.Result
	if result.Conclusion != nil {
		conclusion := *result.Conclusion
		result.Conclusion = &conclusion
	}
	result.Diagnoses = append([]appointments.VisitDiagnosis{}, result.Diagnoses...)
	result.Prescriptions = append([]appointments.Prescription{}, result.Prescriptions...)
	appointment.Result = &result
	return appointment
}

func (store *MemoryStore) GetAppointment(_ context.Context, id int64) (appointments.Appointment, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	appointment, exists := store.appointments[id]
	if !exists {
		return appointments.Appointment{}, model.ErrNotFound
	}
	return copyAppointment(appointment), nil
}

func (store *MemoryStore) CloseVisit(_ context.Context, id int64, input appointments.CloseVisitRequest) (appointments.Appointment, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	appointment, exists := store.appointments[id]
	if !exists {
		return appointments.Appointment{}, model.ErrNotFound
	}
	if appointment.Status != "scheduled" {
		return appointments.Appointment{}, model.ErrInvalidStatus
	}
	for _, diagnosis := range input.Diagnoses {
		if _, exists := store.diagnoses[diagnosis.DiagnosisID]; !exists {
			return appointments.Appointment{}, model.ErrNotFound
		}
	}
	result := &appointments.ClinicalResult{Conclusion: &input.Conclusion, Diagnoses: append([]appointments.VisitDiagnosis{}, input.Diagnoses...), Prescriptions: append([]appointments.Prescription{}, input.Prescriptions...)}
	sort.Slice(result.Diagnoses, func(i, j int) bool { return result.Diagnoses[i].DiagnosisID < result.Diagnoses[j].DiagnosisID })
	appointment.Status = "completed"
	appointment.Result = result
	store.appointments[id] = appointment
	return copyAppointment(appointment), nil
}

func (store *MemoryStore) ListAppointments(_ context.Context, options appointments.AppointmentOptions) (model.Page[appointments.Appointment], error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	if options.PatientID != nil {
		if _, exists := store.patients[*options.PatientID]; !exists {
			return model.Page[appointments.Appointment]{}, model.ErrNotFound
		}
	}
	if options.DoctorID != nil {
		if _, exists := store.doctors[*options.DoctorID]; !exists {
			return model.Page[appointments.Appointment]{}, model.ErrNotFound
		}
	}
	items := []appointments.Appointment{}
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

func compareAppointments(left, right appointments.Appointment, sortField string) int {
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
