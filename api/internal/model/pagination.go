package model

type Page[T any] struct {
	Items  []T `json:"items"`
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type ListOptions struct {
	Limit        int
	Offset       int
	Sort         string
	Search       string
	RecordNumber *string
	Code         *string
	SpecialtyID  *int64
	Active       *bool
}
