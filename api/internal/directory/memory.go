package directory

import (
	"sort"
	"strings"
	"sync"
)

type MemoryStore struct {
	appointments      map[int64]Appointment
	nextAppointmentID int64
	mutex             sync.Mutex
	patients          map[int64]Patient
	nextPatientID     int64
	doctors           map[int64]Doctor
	nextDoctorID      int64
	specialties       map[int64]Specialty
	nextSpecialtyID   int64
	diagnoses         map[int64]Diagnosis
	nextDiagnosisID   int64
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		appointments: map[int64]Appointment{},
		patients:     map[int64]Patient{},
		doctors:      map[int64]Doctor{},
		specialties:  map[int64]Specialty{},
		diagnoses:    map[int64]Diagnosis{},
	}
}

func matchesSearch(value, search string) bool {
	return strings.Contains(strings.ToLower(value), strings.ToLower(search))
}

func memoryPage[T any](items []T, options ListOptions, compare func(T, T, string) int) Page[T] {
	sort.Slice(items, func(i, j int) bool { return compare(items[i], items[j], options.Sort) < 0 })
	page := Page[T]{Items: []T{}, Total: len(items), Limit: options.Limit, Offset: options.Offset}
	if options.Offset < len(items) {
		end := options.Offset + min(options.Limit, len(items)-options.Offset)
		page.Items = items[options.Offset:end]
	}
	return page
}
