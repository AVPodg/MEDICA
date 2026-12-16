package dto

import (
	"time"

	"github.com/AVPodg/MEDICA/api/internal/model"
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

type Patient struct {
	ID           int64  `json:"id"`
	RecordNumber string `json:"recordNumber"`
	FullName     string `json:"fullName"`
	BirthDate    string `json:"birthDate"`
	Phone        string `json:"phone"`
}

func PatientResponse(value model.Patient) Patient {
	return Patient{ID: value.ID, RecordNumber: value.RecordNumber, FullName: value.FullName, BirthDate: value.BirthDate.Time().Format(time.DateOnly), Phone: value.Phone}
}
func PatientPage(page model.Page[model.Patient]) model.Page[Patient] {
	result := model.Page[Patient]{Items: make([]Patient, len(page.Items)), Total: page.Total, Limit: page.Limit, Offset: page.Offset}
	for index, value := range page.Items {
		result.Items[index] = PatientResponse(value)
	}
	return result
}

type Appointment struct {
	ID          int64                   `json:"id"`
	PatientID   int64                   `json:"patientId"`
	DoctorID    int64                   `json:"doctorId"`
	ScheduledAt string                  `json:"scheduledAt"`
	Duration    int                     `json:"duration"`
	Status      model.AppointmentStatus `json:"status"`
	Complaint   string                  `json:"complaint"`
	Result      *model.ClinicalResult   `json:"result"`
}

func AppointmentResponse(value model.Appointment) Appointment {
	return Appointment{ID: value.ID, PatientID: value.PatientID, DoctorID: value.DoctorID,
		ScheduledAt: value.ScheduledAt.In(validation.Moscow).Format(time.RFC3339Nano),
		Duration:    int(value.Duration / time.Minute), Status: value.Status, Complaint: value.Complaint, Result: value.Result}
}
func AppointmentPage(page model.Page[model.Appointment]) model.Page[Appointment] {
	result := model.Page[Appointment]{Items: make([]Appointment, len(page.Items)), Total: page.Total, Limit: page.Limit, Offset: page.Offset}
	for index, value := range page.Items {
		result.Items[index] = AppointmentResponse(value)
	}
	return result
}
func ReportResponse(value model.Report) model.Report {
	result := value
	result.Rows = make([][]any, len(value.Rows))
	for rowIndex, row := range value.Rows {
		result.Rows[rowIndex] = make([]any, len(row))
		for column, cell := range row {
			switch typed := cell.(type) {
			case model.Date:
				cell = typed.Time().Format(time.DateOnly)
			case time.Time:
				cell = typed.In(validation.Moscow).Format(time.RFC3339Nano)
			}
			result.Rows[rowIndex][column] = cell
		}
	}
	return result
}
