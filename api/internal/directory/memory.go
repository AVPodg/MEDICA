package directory

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
)

type MemoryStore struct {
	mutex   sync.Mutex
	records map[string]map[int64]Record
	nextID  map[string]int64
}

func NewMemoryStore() *MemoryStore {
	store := &MemoryStore{records: map[string]map[int64]Record{}, nextID: map[string]int64{}}
	for name := range resources {
		store.records[name] = map[int64]Record{}
	}
	return store
}

func copyRecord(record Record) Record {
	copy := Record{}
	for key, value := range record {
		copy[key] = value
	}
	return copy
}

func (s *MemoryStore) Get(_ context.Context, name string, id int64) (Record, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	record, exists := s.records[name][id]
	if !exists {
		return nil, ErrNotFound
	}
	return copyRecord(record), nil
}

func (s *MemoryStore) List(_ context.Context, name string, options ListOptions) (Page, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	page := Page{Items: []Record{}, Limit: options.Limit, Offset: options.Offset}
	if id, ok := options.Filters["specialtyId"]; ok && s.records["specialties"][id.(int64)] == nil {
		return page, ErrNotFound
	}
	matches := []Record{}
	for _, record := range s.records[name] {
		match := true
		for key, value := range options.Filters {
			actual := record[resources[name].Filters[key]]
			if key == "search" {
				match = match && strings.Contains(strings.ToLower(actual.(string)), strings.ToLower(value.(string)))
			} else {
				match = match && actual == value
			}
		}
		if match {
			matches = append(matches, copyRecord(record))
		}
	}
	field := strings.TrimPrefix(options.Sort, "-")
	descending := strings.HasPrefix(options.Sort, "-")
	sort.Slice(matches, func(i, j int) bool {
		left, right := matches[i][field], matches[j][field]
		if left == right {
			return matches[i]["id"].(int64) < matches[j]["id"].(int64)
		}
		less := false
		if field == "id" {
			less = left.(int64) < right.(int64)
		} else {
			less = fmt.Sprint(left) < fmt.Sprint(right)
		}
		if descending {
			return !less
		}
		return less
	})
	page.Total = len(matches)
	if options.Offset < len(matches) {
		end := options.Offset + min(options.Limit, len(matches)-options.Offset)
		page.Items = matches[options.Offset:end]
	}
	return page, nil
}

func (s *MemoryStore) check(name string, id int64, record Record) error {
	if name == "doctors" && s.records["specialties"][record["specialtyId"].(int64)] == nil {
		return ErrNotFound
	}
	for otherID, other := range s.records[name] {
		if otherID == id {
			continue
		}
		for _, field := range resources[name].Fields {
			if field.Unique && record[field.Name] == other[field.Name] {
				return ErrDuplicate
			}
		}
	}
	return nil
}

func (s *MemoryStore) Create(_ context.Context, name string, record Record) (int64, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if err := s.check(name, 0, record); err != nil {
		return 0, err
	}
	s.nextID[name]++
	id := s.nextID[name]
	stored := copyRecord(record)
	stored["id"] = id
	s.records[name][id] = stored
	return id, nil
}

func (s *MemoryStore) Update(_ context.Context, name string, id int64, changes Record) (Record, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	current, exists := s.records[name][id]
	if !exists {
		return nil, ErrNotFound
	}
	updated := copyRecord(current)
	for key, value := range changes {
		updated[key] = value
	}
	if err := s.check(name, id, updated); err != nil {
		return nil, err
	}
	s.records[name][id] = updated
	return copyRecord(updated), nil
}

func (s *MemoryStore) Delete(_ context.Context, name string, id int64) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.records[name][id] == nil {
		return ErrNotFound
	}
	if name == "specialties" {
		for _, doctor := range s.records["doctors"] {
			if doctor["specialtyId"] == id {
				return ErrLinked
			}
		}
	}
	delete(s.records[name], id)
	return nil
}
