package httpapi

import (
	"bytes"
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lib/pq"

	"github.com/AVPodg/MEDICA/api/internal/model"
	"github.com/AVPodg/MEDICA/api/internal/validation"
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

func ProtectWrites(next http.Handler) http.Handler {
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		WriteJSON(response, http.StatusForbidden, errorResponse{
			Code:    "cross_origin",
			Message: "Изменять данные можно только со страницы приложения.",
		})
	}))
	return protection.Handler(next)
}

func WithRequest(next http.HandlerFunc) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		query, err := url.ParseQuery(request.URL.RawQuery)
		if err != nil || query.Has("") {
			WriteValidationError(response, "query")
			return
		}
		isList := (request.Method == http.MethodGet || request.Method == http.MethodHead) && request.PathValue("id") == ""
		if !isList && len(query) > 0 {
			WriteValidationError(response, "query")
			return
		}
		ctx, cancel := context.WithTimeout(request.Context(), 5*time.Second)
		defer cancel()
		next(response, request.WithContext(ctx))
	}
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

func ParseID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 1 || id > validation.MaximumID {
		return 0, errors.New("invalid ID")
	}
	return id, nil
}

func ReadID(response http.ResponseWriter, request *http.Request) (int64, bool) {
	id, err := ParseID(request.PathValue("id"))
	if err != nil {
		WriteValidationError(response, "id")
		return 0, false
	}
	return id, true
}

func ReadJSON(response http.ResponseWriter, request *http.Request, input any, allowedFields []string) bool {
	mediaType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		WriteValidationError(response, "Content-Type")
		return false
	}
	data, err := io.ReadAll(http.MaxBytesReader(response, request.Body, 1<<20))
	if err != nil || !utf8.Valid(data) {
		WriteValidationError(response, "body")
		return false
	}
	if field := DecodeObject(data, input, allowedFields); field != "" {
		WriteValidationError(response, field)
		return false
	}
	return true
}

func DecodeObject(data []byte, input any, allowedFields []string) string {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil || len(fields) == 0 {
		return "body"
	}
	for name, value := range fields {
		if name == "" {
			return "body"
		}
		if !slices.Contains(allowedFields, name) || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return name
		}
	}
	if err := json.Unmarshal(data, input); err != nil {
		return "body"
	}
	return ""
}

func ReadListOptions(request *http.Request, sortColumns map[string]string, allowedFilters []string) (model.ListOptions, string) {
	options := model.ListOptions{Limit: 20, Sort: "id"}
	for name, values := range request.URL.Query() {
		if len(values) != 1 {
			return options, name
		}
		value := values[0]
		if !validation.ValidOptionalText(value, 0) {
			return options, name
		}
		if name != "limit" && name != "offset" && name != "sort" && !slices.Contains(allowedFilters, name) {
			return options, name
		}
		switch name {
		case "limit":
			limit, err := strconv.Atoi(value)
			if err != nil || limit < 1 || limit > 100 {
				return options, name
			}
			options.Limit = limit
		case "offset":
			offset, err := strconv.Atoi(value)
			if err != nil || offset < 0 {
				return options, name
			}
			options.Offset = offset
		case "sort":
			if _, exists := sortColumns[strings.TrimPrefix(value, "-")]; !exists {
				return options, name
			}
			options.Sort = value
		case "search":
			if value == "" {
				return options, name
			}
			options.Search = value
		case "recordNumber":
			options.RecordNumber = &value
		case "code":
			options.Code = &value
		case "specialtyId":
			id, err := ParseID(value)
			if err != nil {
				return options, name
			}
			options.SpecialtyID = &id
		case "active":
			if value != "true" && value != "false" {
				return options, name
			}
			active := value == "true"
			options.Active = &active
		}
	}
	return options, ""
}
