package directory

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
)

const maximumID int64 = 9007199254740991

type Handler struct{ store Store }

type createdRecord struct {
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

func Register(mux *http.ServeMux, store Store) {
	handler := &Handler{store: store}
	mux.HandleFunc("GET /patients", withRequest(handler.listPatients))
	mux.HandleFunc("POST /patients", withRequest(handler.createPatient))
	mux.HandleFunc("GET /patients/{id}", withRequest(handler.getPatient))
	mux.HandleFunc("PATCH /patients/{id}", withRequest(handler.updatePatient))
	mux.HandleFunc("DELETE /patients/{id}", withRequest(handler.deletePatient))
	mux.HandleFunc("GET /doctors", withRequest(handler.listDoctors))
	mux.HandleFunc("POST /doctors", withRequest(handler.createDoctor))
	mux.HandleFunc("GET /doctors/{id}", withRequest(handler.getDoctor))
	mux.HandleFunc("PATCH /doctors/{id}", withRequest(handler.updateDoctor))
	mux.HandleFunc("DELETE /doctors/{id}", withRequest(handler.deleteDoctor))
	mux.HandleFunc("GET /specialties", withRequest(handler.listSpecialties))
	mux.HandleFunc("POST /specialties", withRequest(handler.createSpecialty))
	mux.HandleFunc("GET /specialties/{id}", withRequest(handler.getSpecialty))
	mux.HandleFunc("PATCH /specialties/{id}", withRequest(handler.updateSpecialty))
	mux.HandleFunc("DELETE /specialties/{id}", withRequest(handler.deleteSpecialty))
	mux.HandleFunc("GET /diagnoses", withRequest(handler.listDiagnoses))
	mux.HandleFunc("POST /diagnoses", withRequest(handler.createDiagnosis))
	mux.HandleFunc("GET /diagnoses/{id}", withRequest(handler.getDiagnosis))
	mux.HandleFunc("PATCH /diagnoses/{id}", withRequest(handler.updateDiagnosis))
	mux.HandleFunc("DELETE /diagnoses/{id}", withRequest(handler.deleteDiagnosis))
}

func ProtectWrites(next http.Handler) http.Handler {
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		writeJSON(response, http.StatusForbidden, errorResponse{
			Code:    "cross_origin",
			Message: "Изменять данные можно только со страницы приложения.",
		})
	}))
	return protection.Handler(next)
}

func withRequest(next http.HandlerFunc) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		query, err := url.ParseQuery(request.URL.RawQuery)
		if err != nil || query.Has("") {
			writeValidationError(response, "query")
			return
		}
		isList := (request.Method == http.MethodGet || request.Method == http.MethodHead) && request.PathValue("id") == ""
		if !isList && len(query) > 0 {
			writeValidationError(response, "query")
			return
		}
		ctx, cancel := context.WithTimeout(request.Context(), 5*time.Second)
		defer cancel()
		next(response, request.WithContext(ctx))
	}
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.Header().Set("Cache-Control", "no-store")
	response.WriteHeader(status)
	json.NewEncoder(response).Encode(value)
}

func writeError(response http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	body := errorResponse{Code: "internal_error", Message: "Внутренняя ошибка сервиса."}
	switch {
	case errors.Is(err, ErrNotFound):
		status = http.StatusNotFound
		body = errorResponse{Code: "not_found", Message: "Запись не найдена."}
	case errors.Is(err, ErrDuplicate):
		status = http.StatusConflict
		body = errorResponse{Code: "duplicate_record", Message: "Уникальное значение уже занято."}
	case errors.Is(err, ErrLinked):
		status = http.StatusConflict
		body = errorResponse{Code: "linked_record", Message: "У записи есть связанные данные."}
	case errors.Is(err, ErrDoctorBusy):
		status = http.StatusConflict
		body = errorResponse{Code: "doctor_busy", Message: "Врач уже занят в этом интервале."}
	case errors.Is(err, ErrPatientBusy):
		status = http.StatusConflict
		body = errorResponse{Code: "patient_busy", Message: "У пациента уже есть приём в этом интервале."}
	case errors.Is(err, ErrInactiveDoctor):
		status = http.StatusConflict
		body = errorResponse{Code: "inactive_doctor", Message: "Врач не принимает новые записи."}
	case errors.Is(err, ErrInvalidStatus):
		status = http.StatusConflict
		body = errorResponse{Code: "invalid_status", Message: "Операция доступна только для запланированного приёма."}
	case errors.Is(err, ErrInvalidInput):
		writeValidationError(response, "body")
		return
	case unavailable(err):
		status = http.StatusServiceUnavailable
		body = errorResponse{Code: "unavailable", Message: "База данных временно недоступна."}
	}
	writeJSON(response, status, body)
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

func writeValidationError(response http.ResponseWriter, field string) {
	writeJSON(response, http.StatusUnprocessableEntity, errorResponse{
		Code:    "validation_error",
		Message: "Проверьте поля запроса.",
		Details: []fieldError{{Field: field, Message: "Недопустимое или отсутствующее значение."}},
	})
}

func parseID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 1 || id > maximumID {
		return 0, errors.New("invalid ID")
	}
	return id, nil
}

func readID(response http.ResponseWriter, request *http.Request) (int64, bool) {
	id, err := parseID(request.PathValue("id"))
	if err != nil {
		writeValidationError(response, "id")
		return 0, false
	}
	return id, true
}

func readJSON(response http.ResponseWriter, request *http.Request, input any, allowedFields []string) bool {
	mediaType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeValidationError(response, "Content-Type")
		return false
	}
	data, err := io.ReadAll(http.MaxBytesReader(response, request.Body, 1<<20))
	if err != nil || !utf8.Valid(data) {
		writeValidationError(response, "body")
		return false
	}
	if field := decodeObject(data, input, allowedFields); field != "" {
		writeValidationError(response, field)
		return false
	}
	return true
}

func decodeObject(data []byte, input any, allowedFields []string) string {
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

func validOptionalText(value string, maximumLength int) bool {
	if strings.ContainsRune(value, 0) || !utf8.ValidString(value) {
		return false
	}
	return maximumLength == 0 || utf8.RuneCountInString(value) <= maximumLength
}

func validRequiredText(value string, maximumLength int) bool {
	return strings.TrimSpace(value) != "" && validOptionalText(value, maximumLength)
}

func validBirthDate(value string) bool {
	date, err := time.Parse("2006-01-02", value)
	if err != nil || date.Year() < 1 {
		return false
	}
	moscow := time.FixedZone("Europe/Moscow", 3*60*60)
	return value <= time.Now().In(moscow).Format("2006-01-02")
}

func readListOptions(request *http.Request, sortColumns map[string]string, allowedFilters []string) (ListOptions, string) {
	options := ListOptions{Limit: 20, Sort: "id"}
	for name, values := range request.URL.Query() {
		if len(values) != 1 {
			return options, name
		}
		value := values[0]
		if !validOptionalText(value, 0) {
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
			id, err := parseID(value)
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
