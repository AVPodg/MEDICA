package directory

import (
	"cmp"
	"context"
	"strings"
)

func (store *MemoryStore) GetSpecialty(_ context.Context, id int64) (Specialty, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	record, exists := store.specialties[id]
	if !exists {
		return Specialty{}, ErrNotFound
	}
	return record, nil
}

func (store *MemoryStore) ListSpecialties(_ context.Context, options ListOptions) (Page[Specialty], error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	items := []Specialty{}
	for _, record := range store.specialties {
		if !matchesSearch(record.Name, options.Search) {
			continue
		}
		items = append(items, record)
	}
	return memoryPage(items, options, compareSpecialties), nil
}

func compareSpecialties(left, right Specialty, sortField string) int {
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

func (store *MemoryStore) checkSpecialty(record Specialty) error {
	for _, existing := range store.specialties {
		if existing.ID == record.ID {
			continue
		}
		if existing.Name == record.Name {
			return ErrDuplicate
		}
	}
	return nil
}

func (store *MemoryStore) CreateSpecialty(_ context.Context, record Specialty) (int64, error) {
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

func (store *MemoryStore) UpdateSpecialty(_ context.Context, id int64, input SpecialtyInput) (Specialty, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	current, exists := store.specialties[id]
	if !exists {
		return Specialty{}, ErrNotFound
	}
	updated := input.applyTo(current)
	if err := store.checkSpecialty(updated); err != nil {
		return Specialty{}, err
	}
	store.specialties[id] = updated
	return updated, nil
}

func (store *MemoryStore) DeleteSpecialty(_ context.Context, id int64) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	if _, exists := store.specialties[id]; !exists {
		return ErrNotFound
	}
	for _, doctor := range store.doctors {
		if doctor.SpecialtyID == id {
			return ErrLinked
		}
	}
	delete(store.specialties, id)
	return nil
}
