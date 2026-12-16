package model

import (
	"time"
)

type Report struct {
	Columns []string `json:"columns"`
	Rows    [][]any  `json:"rows"`
	Total   int      `json:"total"`
	Limit   int      `json:"limit"`
	Offset  int      `json:"offset"`
}

type ReportRequest struct {
	Name        ReportName
	Limit       int
	Offset      int
	DoctorID    int64
	PatientID   int64
	SpecialtyID int64
	From        time.Time
	To          time.Time
	AsOf        time.Time
	Minimum     int64
	Medication  string
}
