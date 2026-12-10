package directory

import (
	"cmp"
	"context"
	"strings"
)

func (store *MemoryStore) GetDoctor(_ context.Context, id int64) (Doctor, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	record, exists := store.doctors[id]
	if !exists {
		return Doctor{}, ErrNotFound
	}
	return record, nil
}

func (store *MemoryStore) ListDoctors(_ context.Context, options ListOptions) (Page[Doctor], error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	if options.SpecialtyID != nil {
		if _, exists := store.specialties[*options.SpecialtyID]; !exists {
			return Page[Doctor]{}, ErrNotFound
		}
	}
	items := []Doctor{}
	for _, record := range store.doctors {
		if options.SpecialtyID != nil && record.SpecialtyID != *options.SpecialtyID {
			continue
		}
		if options.Active != nil && record.Active != *options.Active {
			continue
		}
		if !matchesSearch(record.FullName, options.Search) {
			continue
		}
		items = append(items, record)
	}
	return memoryPage(items, options, compareDoctors), nil
}

func compareDoctors(left, right Doctor, sortField string) int {
	var comparison int
	switch strings.TrimPrefix(sortField, "-") {
	case "fullName":
		comparison = cmp.Compare(left.FullName, right.FullName)
	case "licenseNumber":
		comparison = cmp.Compare(left.LicenseNumber, right.LicenseNumber)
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

func (store *MemoryStore) checkDoctor(record Doctor) error {
	if _, exists := store.specialties[record.SpecialtyID]; !exists {
		return ErrNotFound
	}
	for _, existing := range store.doctors {
		if existing.ID == record.ID {
			continue
		}
		if existing.LicenseNumber == record.LicenseNumber {
			return ErrDuplicate
		}
	}
	return nil
}

func (store *MemoryStore) CreateDoctor(_ context.Context, record Doctor) (int64, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	if err := store.checkDoctor(record); err != nil {
		return 0, err
	}
	store.nextDoctorID++
	record.ID = store.nextDoctorID
	store.doctors[record.ID] = record
	return record.ID, nil
}

func (store *MemoryStore) UpdateDoctor(_ context.Context, id int64, input DoctorInput) (Doctor, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	current, exists := store.doctors[id]
	if !exists {
		return Doctor{}, ErrNotFound
	}
	updated := input.applyTo(current)
	if err := store.checkDoctor(updated); err != nil {
		return Doctor{}, err
	}
	store.doctors[id] = updated
	return updated, nil
}

func (store *MemoryStore) DeleteDoctor(_ context.Context, id int64) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	if _, exists := store.doctors[id]; !exists {
		return ErrNotFound
	}
	for _, appointment := range store.appointments {
		if appointment.DoctorID == id {
			return ErrLinked
		}
	}
	delete(store.doctors, id)
	return nil
}
