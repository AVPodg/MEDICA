package httpapi

import (
	"context"
	"io"
	"net/http"
	"time"
)

func health(ping func(context.Context) error) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		operationContext, cancel := context.WithTimeout(request.Context(), 3*time.Second)
		defer cancel()

		response.Header().Set("Content-Type", "application/json")
		response.Header().Set("Cache-Control", "no-store")
		if err := ping(operationContext); err != nil {
			response.WriteHeader(http.StatusServiceUnavailable)
			io.WriteString(response, `{"status":"unavailable"}`)
			return
		}
		io.WriteString(response, `{"status":"ready"}`)
	}
}
