package model

type AppointmentStatus string

const (
	AppointmentScheduled AppointmentStatus = "scheduled"
	AppointmentCompleted AppointmentStatus = "completed"
	AppointmentCancelled AppointmentStatus = "cancelled"
)

func (status AppointmentStatus) Valid() bool {
	return status == AppointmentScheduled || status == AppointmentCompleted || status == AppointmentCancelled
}
