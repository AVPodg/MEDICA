package directory

import (
	"cmp"
	"context"
	"strings"
)

func (store *MemoryStore) GetPatient(_ context.Context, id int64) (Patient, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	record, exists := store.patients[id]
	if !exists {
		return Patient{}, ErrNotFound
	}
	return record, nil
}

func (store *MemoryStore) ListPatients(_ context.Context, options ListOptions) (Page[Patient], error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	items := []Patient{}
	for _, record := range store.patients {
		if options.RecordNumber != nil && record.RecordNumber != *options.RecordNumber {
			continue
		}
		if !matchesSearch(record.FullName, options.Search) {
			continue
		}
		items = append(items, record)
	}
	return memoryPage(items, options, comparePatients), nil
}

func comparePatients(left, right Patient, sortField string) int {
	var comparison int
	switch strings.TrimPrefix(sortField, "-") {
	case "recordNumber":
		comparison = cmp.Compare(left.RecordNumber, right.RecordNumber)
	case "fullName":
		comparison = cmp.Compare(left.FullName, right.FullName)
	default:
		comparison = cmp.Compare(left.ID, right.ID)
	}
	if comparison == 0 {
		return cmp.Compare(left.ID, right.ID)
	}
	if strings.HasPrefix(sortField, "-") {
		return -comparison
	}
	return comparison
}

func (store *MemoryStore) checkPatient(record Patient) error {
	for _, existing := range store.patients {
		if existing.ID == record.ID {
			continue
		}
		if existing.RecordNumber == record.RecordNumber {
			return ErrDuplicate
		}
	}
	return nil
}

func (store *MemoryStore) CreatePatient(_ context.Context, record Patient) (int64, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	if err := store.checkPatient(record); err != nil {
		return 0, err
	}
	store.nextPatientID++
	record.ID = store.nextPatientID
	store.patients[record.ID] = record
	return record.ID, nil
}

func (store *MemoryStore) UpdatePatient(_ context.Context, id int64, input PatientInput) (Patient, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	current, exists := store.patients[id]
	if !exists {
		return Patient{}, ErrNotFound
	}
	updated := input.applyTo(current)
	if err := store.checkPatient(updated); err != nil {
		return Patient{}, err
	}
	store.patients[id] = updated
	return updated, nil
}

func (store *MemoryStore) DeletePatient(_ context.Context, id int64) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	if _, exists := store.patients[id]; !exists {
		return ErrNotFound
	}
	for _, appointment := range store.appointments {
		if appointment.PatientID == id {
			return ErrLinked
		}
	}
	delete(store.patients, id)
	return nil
}
