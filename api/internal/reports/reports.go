package reports

import (
	"context"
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
	Name        string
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

type ReportSource interface {
	QueryReport(context.Context, ReportRequest) (Report, error)
}
