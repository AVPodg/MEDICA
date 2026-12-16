package repository

import (
	"cmp"
	"context"
	"sort"
	"strings"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

func copyAppointment(appointment model.Appointment) model.Appointment {
	if appointment.Result == nil {
		return appointment
	}
	result := *appointment.Result
	if result.Conclusion != nil {
		conclusion := *result.Conclusion
		result.Conclusion = &conclusion
	}
	result.Diagnoses = append([]model.VisitDiagnosis{}, result.Diagnoses...)
	result.Prescriptions = append([]model.Prescription{}, result.Prescriptions...)
	appointment.Result = &result
	return appointment
}

func (store *MemoryStore) GetAppointment(_ context.Context, id int64) (model.Appointment, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	appointment, exists := store.appointments[id]
	if !exists {
		return model.Appointment{}, model.ErrNotFound
	}
	return copyAppointment(appointment), nil
}

func (store *MemoryStore) CloseVisit(_ context.Context, id int64, input model.CloseVisitRequest) (model.Appointment, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	appointment, exists := store.appointments[id]
	if !exists {
		return model.Appointment{}, model.ErrNotFound
	}
	if appointment.Status != model.AppointmentScheduled {
		return model.Appointment{}, model.ErrInvalidStatus
	}
	for _, diagnosis := range input.Diagnoses {
		if _, exists := store.diagnoses[diagnosis.DiagnosisID]; !exists {
			return model.Appointment{}, model.ErrNotFound
		}
	}
	result := &model.ClinicalResult{Conclusion: &input.Conclusion, Diagnoses: append([]model.VisitDiagnosis{}, input.Diagnoses...), Prescriptions: append([]model.Prescription{}, input.Prescriptions...)}
	sort.Slice(result.Diagnoses, func(i, j int) bool { return result.Diagnoses[i].DiagnosisID < result.Diagnoses[j].DiagnosisID })
	appointment.Status = model.AppointmentCompleted
	appointment.Result = result
	store.appointments[id] = appointment
	return copyAppointment(appointment), nil
}

func (store *MemoryStore) ListAppointments(_ context.Context, options model.AppointmentOptions) (model.Page[model.Appointment], error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	if options.PatientID != nil {
		if _, exists := store.patients[*options.PatientID]; !exists {
			return model.Page[model.Appointment]{}, model.ErrNotFound
		}
	}
	if options.DoctorID != nil {
		if _, exists := store.doctors[*options.DoctorID]; !exists {
			return model.Page[model.Appointment]{}, model.ErrNotFound
		}
	}
	items := []model.Appointment{}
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
		start := appointment.ScheduledAt
		if options.From != nil && (start.Before(*options.From) || !start.Before(*options.To)) {
			continue
		}
		items = append(items, copyAppointment(appointment))
	}
	return memoryPage(items, options.Page, compareAppointments), nil
}

func compareAppointments(left, right model.Appointment, sortField string) int {
	comparison := cmp.Compare(left.ID, right.ID)
	if strings.TrimPrefix(sortField, "-") == "scheduledAt" {
		leftTime := left.ScheduledAt
		rightTime := right.ScheduledAt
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
