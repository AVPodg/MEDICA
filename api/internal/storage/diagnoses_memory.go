package storage

import (
	"cmp"
	"context"
	"strings"

	"github.com/AVPodg/MEDICA/api/internal/directory"
	"github.com/AVPodg/MEDICA/api/internal/model"
)

func (store *MemoryStore) GetDiagnosis(_ context.Context, id int64) (directory.Diagnosis, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	record, exists := store.diagnoses[id]
	if !exists {
		return directory.Diagnosis{}, model.ErrNotFound
	}
	return record, nil
}

func (store *MemoryStore) ListDiagnoses(_ context.Context, options model.ListOptions) (model.Page[directory.Diagnosis], error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	items := []directory.Diagnosis{}
	for _, record := range store.diagnoses {
		if options.Code != nil && record.Code != *options.Code {
			continue
		}
		if !matchesSearch(record.Name, options.Search) {
			continue
		}
		items = append(items, record)
	}
	return memoryPage(items, options, compareDiagnoses), nil
}

func compareDiagnoses(left, right directory.Diagnosis, sortField string) int {
	var comparison int
	switch strings.TrimPrefix(sortField, "-") {
	case "code":
		comparison = cmp.Compare(left.Code, right.Code)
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

func (store *MemoryStore) checkDiagnosis(record directory.Diagnosis) error {
	for _, existing := range store.diagnoses {
		if existing.ID == record.ID {
			continue
		}
		if existing.Code == record.Code {
			return model.ErrDuplicate
		}
	}
	return nil
}

func (store *MemoryStore) CreateDiagnosis(_ context.Context, record directory.Diagnosis) (int64, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	if err := store.checkDiagnosis(record); err != nil {
		return 0, err
	}
	store.nextDiagnosisID++
	record.ID = store.nextDiagnosisID
	store.diagnoses[record.ID] = record
	return record.ID, nil
}

func (store *MemoryStore) UpdateDiagnosis(_ context.Context, id int64, input directory.DiagnosisInput) (directory.Diagnosis, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	current, exists := store.diagnoses[id]
	if !exists {
		return directory.Diagnosis{}, model.ErrNotFound
	}
	updated := input.ApplyTo(current)
	if err := store.checkDiagnosis(updated); err != nil {
		return directory.Diagnosis{}, err
	}
	store.diagnoses[id] = updated
	return updated, nil
}

func (store *MemoryStore) DeleteDiagnosis(_ context.Context, id int64) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	if _, exists := store.diagnoses[id]; !exists {
		return model.ErrNotFound
	}
	for _, appointment := range store.appointments {
		if appointment.Result == nil {
			continue
		}
		for _, diagnosis := range appointment.Result.Diagnoses {
			if diagnosis.DiagnosisID == id {
				return model.ErrLinked
			}
		}
	}
	delete(store.diagnoses, id)
	return nil
}
