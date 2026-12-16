package storage

import (
	"sort"
	"strings"
	"sync"

	"github.com/AVPodg/MEDICA/api/internal/appointments"
	"github.com/AVPodg/MEDICA/api/internal/directory"
	"github.com/AVPodg/MEDICA/api/internal/model"
)

type MemoryStore struct {
	appointments      map[int64]appointments.Appointment
	nextAppointmentID int64
	mutex             sync.Mutex
	patients          map[int64]directory.Patient
	nextPatientID     int64
	doctors           map[int64]directory.Doctor
	nextDoctorID      int64
	specialties       map[int64]directory.Specialty
	nextSpecialtyID   int64
	diagnoses         map[int64]directory.Diagnosis
	nextDiagnosisID   int64
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		appointments: map[int64]appointments.Appointment{},
		patients:     map[int64]directory.Patient{},
		doctors:      map[int64]directory.Doctor{},
		specialties:  map[int64]directory.Specialty{},
		diagnoses:    map[int64]directory.Diagnosis{},
	}
}

func matchesSearch(value, search string) bool {
	return strings.Contains(strings.ToLower(value), strings.ToLower(search))
}

func memoryPage[T any](items []T, options model.ListOptions, compare func(T, T, string) int) model.Page[T] {
	sort.Slice(items, func(i, j int) bool { return compare(items[i], items[j], options.Sort) < 0 })
	page := model.Page[T]{Items: []T{}, Total: len(items), Limit: options.Limit, Offset: options.Offset}
	if options.Offset < len(items) {
		end := options.Offset + min(options.Limit, len(items)-options.Offset)
		page.Items = items[options.Offset:end]
	}
	return page
}
