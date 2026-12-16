package httpapi

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"github.com/lib/pq"
	"io"
	"net"
	"net/http"
	"strings"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

type CreatedRecord struct {
	ID int64 `json:"id"`
}

type fieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type errorResponse struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Details []fieldError `json:"details,omitempty"`
}

func WriteJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.Header().Set("Cache-Control", "no-store")
	response.WriteHeader(status)
	json.NewEncoder(response).Encode(value)
}

func WriteError(response http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	body := errorResponse{Code: "internal_error", Message: "Внутренняя ошибка сервиса."}
	switch {
	case errors.Is(err, model.ErrNotFound):
		status = http.StatusNotFound
		body = errorResponse{Code: "not_found", Message: "Запись не найдена."}
	case errors.Is(err, model.ErrDuplicate):
		status = http.StatusConflict
		body = errorResponse{Code: "duplicate_record", Message: "Уникальное значение уже занято."}
	case errors.Is(err, model.ErrLinked):
		status = http.StatusConflict
		body = errorResponse{Code: "linked_record", Message: "У записи есть связанные данные."}
	case errors.Is(err, model.ErrDoctorBusy):
		status = http.StatusConflict
		body = errorResponse{Code: "doctor_busy", Message: "Врач уже занят в этом интервале."}
	case errors.Is(err, model.ErrPatientBusy):
		status = http.StatusConflict
		body = errorResponse{Code: "patient_busy", Message: "У пациента уже есть приём в этом интервале."}
	case errors.Is(err, model.ErrInactiveDoctor):
		status = http.StatusConflict
		body = errorResponse{Code: "inactive_doctor", Message: "Врач не принимает новые записи."}
	case errors.Is(err, model.ErrInvalidStatus):
		status = http.StatusConflict
		body = errorResponse{Code: "invalid_status", Message: "Операция доступна только для запланированного приёма."}
	case errors.Is(err, model.ErrInvalidInput):
		WriteValidationError(response, "body")
		return
	case unavailable(err):
		status = http.StatusServiceUnavailable
		body = errorResponse{Code: "unavailable", Message: "База данных временно недоступна."}
	}
	WriteJSON(response, status, body)
}

func unavailable(err error) bool {
	var networkError net.Error
	if errors.As(err, &networkError) || errors.Is(err, io.EOF) || errors.Is(err, driver.ErrBadConn) {
		return true
	}
	var postgresError *pq.Error
	if !errors.As(err, &postgresError) {
		return false
	}
	code := string(postgresError.Code)
	return strings.HasPrefix(code, "08") || code == "57P01" || code == "57P03" || code == "53300"
}

func WriteValidationError(response http.ResponseWriter, field string) {
	WriteJSON(response, http.StatusUnprocessableEntity, errorResponse{
		Code:    "validation_error",
		Message: "Проверьте поля запроса.",
		Details: []fieldError{{Field: field, Message: "Недопустимое или отсутствующее значение."}},
	})
}
