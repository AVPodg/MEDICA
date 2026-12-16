package handler

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/AVPodg/MEDICA/api/internal/model"
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

const maximumRequestBodyBytes = 1 << 20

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
	data, err := io.ReadAll(http.MaxBytesReader(response, request.Body, maximumRequestBodyBytes))
	if err != nil || !utf8.Valid(data) {
		WriteValidationError(response, "body")
		return false
	}
	if field := validation.DecodeObject(data, input, allowedFields); field != "" {
		WriteValidationError(response, field)
		return false
	}
	return true
}

func ReadListOptions(request *http.Request, sortFields []string, allowedFilters []string) (model.ListOptions, string) {
	options := model.ListOptions{Limit: model.DefaultPageLimit, Sort: "id"}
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
			if err != nil || limit < 1 || limit > model.MaximumPageLimit {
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
			if !slices.Contains(sortFields, strings.TrimPrefix(value, "-")) {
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
