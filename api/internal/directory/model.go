package directory

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

type Record map[string]any

type Page struct {
	Items  []Record `json:"items"`
	Total  int      `json:"total"`
	Limit  int      `json:"limit"`
	Offset int      `json:"offset"`
}

type ListOptions struct {
	Limit   int
	Offset  int
	Sort    string
	Filters Record
}

type Store interface {
	List(context.Context, string, ListOptions) (Page, error)
	Get(context.Context, string, int64) (Record, error)
	Create(context.Context, string, Record) (int64, error)
	Update(context.Context, string, int64, Record) (Record, error)
	Delete(context.Context, string, int64) error
}

var (
	ErrNotFound  = errors.New("not_found")
	ErrDuplicate = errors.New("duplicate_record")
	ErrLinked    = errors.New("linked_record")
)

type field struct {
	Name      string
	Column    string
	Kind      string
	MaxLength int
	Optional  bool
	Default   any
	Unique    bool
}

type resource struct {
	Table   string
	ID      string
	Fields  []field
	Sorts   []string
	Filters map[string]string
}

var resources = map[string]resource{
	"patients": {
		Table: "patient", ID: "patient_id",
		Fields: []field{
			{Name: "recordNumber", Column: "medical_record_number", Kind: "string", MaxLength: 20, Unique: true},
			{Name: "fullName", Column: "full_name", Kind: "string"},
			{Name: "birthDate", Column: "birth_date", Kind: "date"},
			{Name: "phone", Column: "phone", Kind: "string", MaxLength: 20, Optional: true, Default: ""},
		},
		Sorts:   []string{"id", "fullName", "recordNumber"},
		Filters: map[string]string{"recordNumber": "recordNumber", "search": "fullName"},
	},
	"doctors": {
		Table: "doctor", ID: "doctor_id",
		Fields: []field{
			{Name: "fullName", Column: "full_name", Kind: "string"},
			{Name: "licenseNumber", Column: "license_number", Kind: "string", MaxLength: 30, Unique: true},
			{Name: "specialtyId", Column: "specialty_id", Kind: "id"},
			{Name: "active", Column: "is_active", Kind: "bool", Optional: true, Default: true},
		},
		Sorts:   []string{"id", "fullName", "licenseNumber"},
		Filters: map[string]string{"specialtyId": "specialtyId", "active": "active", "search": "fullName"},
	},
	"specialties": {
		Table: "specialty", ID: "specialty_id",
		Fields: []field{{Name: "name", Column: "name", Kind: "string", Unique: true}},
		Sorts:  []string{"id", "name"}, Filters: map[string]string{"search": "name"},
	},
	"diagnoses": {
		Table: "diagnosis", ID: "diagnosis_id",
		Fields: []field{
			{Name: "code", Column: "code", Kind: "string", MaxLength: 12, Unique: true},
			{Name: "name", Column: "name", Kind: "string"},
		},
		Sorts: []string{"id", "code", "name"}, Filters: map[string]string{"code": "code", "search": "name"},
	},
}

func (r resource) column(name string) string {
	if name == "id" {
		return r.ID
	}
	for _, field := range r.Fields {
		if field.Name == name {
			return field.Column
		}
	}
	panic("unknown directory field: " + name)
}

func (r resource) selection() string {
	fields := []string{fmt.Sprintf("'id', %s", r.ID)}
	for _, field := range r.Fields {
		column := field.Column
		if field.Kind == "date" {
			column = "to_char(" + column + ", 'YYYY-MM-DD')"
		}
		if field.Optional && field.Kind == "string" {
			column = "COALESCE(" + column + ", '')"
		}
		fields = append(fields, fmt.Sprintf("'%s', %s", field.Name, column))
	}
	return "json_build_object(" + strings.Join(fields, ", ") + ")"
}
