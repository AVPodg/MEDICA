package storage

import (
	"cmp"
	"context"
	"strings"

	"github.com/AVPodg/MEDICA/api/internal/directory"
	"github.com/AVPodg/MEDICA/api/internal/model"
)

func (store *MemoryStore) GetSpecialty(_ context.Context, id int64) (directory.Specialty, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	record, exists := store.specialties[id]
	if !exists {
		return directory.Specialty{}, model.ErrNotFound
	}
	return record, nil
}

func (store *MemoryStore) ListSpecialties(_ context.Context, options model.ListOptions) (model.Page[directory.Specialty], error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	items := []directory.Specialty{}
	for _, record := range store.specialties {
		if !matchesSearch(record.Name, options.Search) {
			continue
		}
		items = append(items, record)
	}
	return memoryPage(items, options, compareSpecialties), nil
}

func compareSpecialties(left, right directory.Specialty, sortField string) int {
	var comparison int
	switch strings.TrimPrefix(sortField, "-") {
	case "name":
		comparison = cmp.Compare(left.Name, right.Name)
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

func (store *MemoryStore) checkSpecialty(record directory.Specialty) error {
	for _, existing := range store.specialties {
		if existing.ID == record.ID {
			continue
		}
		if existing.Name == record.Name {
			return model.ErrDuplicate
		}
	}
	return nil
}

func (store *MemoryStore) CreateSpecialty(_ context.Context, record directory.Specialty) (int64, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	if err := store.checkSpecialty(record); err != nil {
		return 0, err
	}
	store.nextSpecialtyID++
	record.ID = store.nextSpecialtyID
	store.specialties[record.ID] = record
	return record.ID, nil
}

func (store *MemoryStore) UpdateSpecialty(_ context.Context, id int64, input directory.SpecialtyInput) (directory.Specialty, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	current, exists := store.specialties[id]
	if !exists {
		return directory.Specialty{}, model.ErrNotFound
	}
	updated := input.ApplyTo(current)
	if err := store.checkSpecialty(updated); err != nil {
		return directory.Specialty{}, err
	}
	store.specialties[id] = updated
	return updated, nil
}

func (store *MemoryStore) DeleteSpecialty(_ context.Context, id int64) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	if _, exists := store.specialties[id]; !exists {
		return model.ErrNotFound
	}
	for _, doctor := range store.doctors {
		if doctor.SpecialtyID == id {
			return model.ErrLinked
		}
	}
	delete(store.specialties, id)
	return nil
}
