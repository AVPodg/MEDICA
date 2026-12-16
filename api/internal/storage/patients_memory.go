package storage

import (
	"cmp"
	"context"
	"strings"

	"github.com/AVPodg/MEDICA/api/internal/directory"
	"github.com/AVPodg/MEDICA/api/internal/model"
)

func (store *MemoryStore) GetPatient(_ context.Context, id int64) (directory.Patient, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	record, exists := store.patients[id]
	if !exists {
		return directory.Patient{}, model.ErrNotFound
	}
	return record, nil
}

func (store *MemoryStore) ListPatients(_ context.Context, options model.ListOptions) (model.Page[directory.Patient], error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	items := []directory.Patient{}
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

func comparePatients(left, right directory.Patient, sortField string) int {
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

func (store *MemoryStore) checkPatient(record directory.Patient) error {
	for _, existing := range store.patients {
		if existing.ID == record.ID {
			continue
		}
		if existing.RecordNumber == record.RecordNumber {
			return model.ErrDuplicate
		}
	}
	return nil
}

func (store *MemoryStore) CreatePatient(_ context.Context, record directory.Patient) (int64, error) {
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

func (store *MemoryStore) UpdatePatient(_ context.Context, id int64, input directory.PatientInput) (directory.Patient, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	current, exists := store.patients[id]
	if !exists {
		return directory.Patient{}, model.ErrNotFound
	}
	updated := input.ApplyTo(current)
	if err := store.checkPatient(updated); err != nil {
		return directory.Patient{}, err
	}
	store.patients[id] = updated
	return updated, nil
}

func (store *MemoryStore) DeletePatient(_ context.Context, id int64) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	if _, exists := store.patients[id]; !exists {
		return model.ErrNotFound
	}
	for _, appointment := range store.appointments {
		if appointment.PatientID == id {
			return model.ErrLinked
		}
	}
	delete(store.patients, id)
	return nil
}
