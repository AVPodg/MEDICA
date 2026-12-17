package handler

import (
	"net/http"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/handler/dto"
	"github.com/AVPodg/MEDICA/api/internal/model"
	"github.com/AVPodg/MEDICA/api/internal/service"
)

type selfHandler struct{ service service.Self }

type selfInput struct {
	RecordNumber  string `json:"recordNumber"`
	BirthDate     string `json:"birthDate"`
	DoctorID      int64  `json:"doctorId"`
	Day           string `json:"day"`
	AppointmentID *int64 `json:"appointmentId"`
	ScheduledAt   string `json:"scheduledAt"`
	Complaint     string `json:"complaint"`
}

type selfAction func(http.ResponseWriter, *http.Request, model.Patient, selfInput) error

func registerSelf(mux *http.ServeMux, self service.Self) {
	h := selfHandler{self}
	mux.HandleFunc("POST /self/register", WithRequest(h.register))
	mux.HandleFunc("POST /self/identify", h.withCard(h.identify))
	mux.HandleFunc("POST /self/slots", h.withCard(h.slots, "doctorId", "day", "appointmentId"))
	mux.HandleFunc("POST /self/appointments/list", h.withCard(h.list))
	mux.HandleFunc("POST /self/appointments", h.withCard(h.book, "doctorId", "scheduledAt", "complaint"))
	mux.HandleFunc("POST /self/appointments/{id}/reschedule", h.withCard(h.change(true), "scheduledAt"))
	mux.HandleFunc("POST /self/appointments/{id}/cancel", h.withCard(h.change(false)))
}

// Для всех действий с существующей картой ID пациента определяет сервер.
func (h selfHandler) withCard(action selfAction, extra ...string) http.HandlerFunc {
	fields := append([]string{"recordNumber", "birthDate"}, extra...)
	return WithRequest(func(w http.ResponseWriter, r *http.Request) {
		var input selfInput
		if !ReadJSON(w, r, &input, fields) {
			return
		}
		birth, err := dto.ParseDate(input.BirthDate, "birthDate")
		if err != nil {
			WriteError(w, err)
			return
		}
		patient, err := h.service.Identify(r.Context(), input.RecordNumber, birth)
		if err != nil {
			WriteError(w, err)
			return
		}
		if err := action(w, r, patient, input); err != nil {
			WriteError(w, err)
		}
	})
}

func (h selfHandler) register(w http.ResponseWriter, r *http.Request) {
	var body dto.PatientInput
	if !ReadJSON(w, r, &body, []string{"fullName", "birthDate", "phone"}) {
		return
	}
	input, err := body.Model()
	if err != nil {
		WriteError(w, err)
		return
	}
	patient, err := h.service.Register(r.Context(), input)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, dto.PatientResponse(patient))
}

func (h selfHandler) identify(w http.ResponseWriter, _ *http.Request, p model.Patient, _ selfInput) error {
	WriteJSON(w, http.StatusOK, dto.PatientResponse(p))
	return nil
}

func (h selfHandler) list(w http.ResponseWriter, r *http.Request, p model.Patient, _ selfInput) error {
	visits, err := h.service.Visits(r.Context(), p.ID)
	if err != nil {
		return err
	}
	items := make([]dto.Appointment, len(visits))
	for i, v := range visits {
		items[i] = dto.AppointmentResponse(v)
	}
	WriteJSON(w, http.StatusOK, map[string]any{"items": items})
	return nil
}

func (h selfHandler) slots(w http.ResponseWriter, r *http.Request, p model.Patient, in selfInput) error {
	day, err := dto.ParseDate(in.Day, "day")
	if err != nil {
		return err
	}
	slots, err := h.service.Slots(r.Context(), p.ID, in.DoctorID, day, in.AppointmentID)
	if err != nil {
		return err
	}
	WriteJSON(w, http.StatusOK, map[string]any{"slots": slots})
	return nil
}

func (h selfHandler) book(w http.ResponseWriter, r *http.Request, p model.Patient, in selfInput) error {
	start, err := dto.ParseTimestamp(in.ScheduledAt, "scheduledAt")
	if err != nil {
		return err
	}
	id, err := h.service.Book(r.Context(), p.ID, in.DoctorID, start, in.Complaint)
	if err != nil {
		return err
	}
	WriteJSON(w, http.StatusCreated, CreatedRecord{ID: id})
	return nil
}

func (h selfHandler) change(move bool) selfAction {
	return func(w http.ResponseWriter, r *http.Request, p model.Patient, in selfInput) error {
		id, ok := ReadID(w, r)
		if !ok {
			return nil
		}
		var start *time.Time
		if move {
			t, err := dto.ParseTimestamp(in.ScheduledAt, "scheduledAt")
			if err != nil {
				return err
			}
			start = &t
		}
		if err := h.service.Change(r.Context(), p.ID, id, start); err != nil {
			return err
		}
		WriteJSON(w, http.StatusOK, CreatedRecord{ID: id})
		return nil
	}
}
