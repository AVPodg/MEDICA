package validation

import (
	"bytes"
	"encoding/json"
	"slices"
)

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
