package directory

import (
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

func Register(mux *http.ServeMux, store Store) {
	handler := &Handler{store: store}
	for name := range resources {
		mux.Handle("GET /"+name, handler)
		mux.Handle("POST /"+name, handler)
		mux.Handle("GET /"+name+"/{id}", handler)
		mux.Handle("PATCH /"+name+"/{id}", handler)
		mux.Handle("DELETE /"+name+"/{id}", handler)
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if value != nil {
		json.NewEncoder(w).Encode(value)
	}
}

func writeError(w http.ResponseWriter, err error) {
	status, code, message := http.StatusInternalServerError, "internal_error", "Внутренняя ошибка сервиса."
	switch {
	case errors.Is(err, ErrNotFound):
		status, code, message = 404, "not_found", "Запись не найдена."
	case errors.Is(err, ErrDuplicate):
		status, code, message = 409, "duplicate_record", "Уникальное значение уже занято."
	case errors.Is(err, ErrLinked):
		status, code, message = 409, "linked_record", "У записи есть связанные данные."
	default:
		if unavailable(err) {
			status, code, message = 503, "unavailable", "База данных временно недоступна."
		}
	}
	writeJSON(w, status, Record{"code": code, "message": message})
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

func invalid(w http.ResponseWriter, field string) {
	writeJSON(w, 422, Record{"code": "validation_error", "message": "Проверьте поля запроса.", "details": []Record{{"field": field, "message": "Недопустимое или отсутствующее значение."}}})
}

func parseID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 1 || id > maximumID {
		return 0, errors.New("invalid ID")
	}
	return id, nil
}

func validateRecord(record Record, r resource, creating bool) string {
	if len(record) == 0 {
		return "body"
	}
	for name := range record {
		found := slices.ContainsFunc(r.Fields, func(field field) bool { return field.Name == name })
		if !found {
			return name
		}
	}
	for _, field := range r.Fields {
		value, exists := record[field.Name]
		if !exists {
			if !creating {
				continue
			}
			if !field.Optional {
				return field.Name
			}
			record[field.Name] = field.Default
			continue
		}
		switch field.Kind {
		case "string", "date":
			text, ok := value.(string)
			if !ok || !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
				return field.Name
			}
			if !field.Optional && strings.TrimSpace(text) == "" {
				return field.Name
			}
			if field.MaxLength > 0 && utf8.RuneCountInString(text) > field.MaxLength {
				return field.Name
			}
			if field.Kind == "date" {
				date, err := time.Parse("2006-01-02", text)
				moscow := time.FixedZone("Europe/Moscow", 3*60*60)
				if err != nil || text > time.Now().In(moscow).Format("2006-01-02") || date.Year() < 1 {
					return field.Name
				}
			}
		case "bool":
			if _, ok := value.(bool); !ok {
				return field.Name
			}
		case "id":
			number, ok := value.(json.Number)
			if !ok {
				return field.Name
			}
			id, err := parseID(string(number))
			if err != nil {
				return field.Name
			}
			record[field.Name] = id
		}
	}
	return ""
}

func listOptions(request *http.Request, r resource) (ListOptions, string) {
	options := ListOptions{Limit: 20, Sort: "id", Filters: Record{}}
	for key, values := range request.URL.Query() {
		if len(values) != 1 {
			return options, key
		}
		value := values[0]
		switch key {
		case "limit", "offset":
			number, err := strconv.Atoi(value)
			if err != nil || number < 0 || key == "limit" && (number < 1 || number > 100) {
				return options, key
			}
			if key == "limit" {
				options.Limit = number
			} else {
				options.Offset = number
			}
		case "sort":
			if !slices.Contains(r.Sorts, strings.TrimPrefix(value, "-")) {
				return options, key
			}
			options.Sort = value
		default:
			if _, exists := r.Filters[key]; !exists {
				return options, key
			}
			if strings.ContainsRune(value, 0) || !utf8.ValidString(value) {
				return options, key
			}
			switch key {
			case "specialtyId":
				id, err := parseID(value)
				if err != nil {
					return options, key
				}
				options.Filters[key] = id
			case "active":
				if value != "true" && value != "false" {
					return options, key
				}
				options.Filters[key] = value == "true"
			default:
				if key == "search" && value == "" {
					return options, key
				}
				options.Filters[key] = value
			}
		}
	}
	return options, ""
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, request *http.Request) {
	if _, err := url.ParseQuery(request.URL.RawQuery); err != nil {
		invalid(w, "query")
		return
	}
	ctx, cancel := context.WithTimeout(request.Context(), 5*time.Second)
	defer cancel()
	name := strings.Split(strings.Trim(request.URL.Path, "/"), "/")[0]
	r := resources[name]
	idText := request.PathValue("id")
	var id int64
	if idText != "" {
		var err error
		id, err = parseID(idText)
		if err != nil {
			invalid(w, "id")
			return
		}
	}
	if request.Method == "GET" && idText == "" {
		options, field := listOptions(request, r)
		if field != "" {
			invalid(w, field)
			return
		}
		page, err := h.store.List(ctx, name, options)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, 200, page)
		return
	}
	if len(request.URL.Query()) > 0 {
		invalid(w, "query")
		return
	}
	switch request.Method {
	case "GET":
		record, err := h.store.Get(ctx, name, id)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, 200, record)
	case "DELETE":
		if err := h.store.Delete(ctx, name, id); err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, 204, nil)
	default:
		mediaType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
		if err != nil || mediaType != "application/json" {
			invalid(w, "Content-Type")
			return
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, request.Body, 1<<20))
		decoder.UseNumber()
		var record Record
		if err := decoder.Decode(&record); err != nil {
			invalid(w, "body")
			return
		}
		if decoder.Decode(new(any)) != io.EOF {
			invalid(w, "body")
			return
		}
		if field := validateRecord(record, r, request.Method == "POST"); field != "" {
			invalid(w, field)
			return
		}
		if request.Method == "POST" {
			id, err := h.store.Create(ctx, name, record)
			if err != nil {
				writeError(w, err)
				return
			}
			writeJSON(w, 201, Record{"id": id})
		} else {
			updated, err := h.store.Update(ctx, name, id, record)
			if err != nil {
				writeError(w, err)
				return
			}
			writeJSON(w, 200, updated)
		}
	}
}
