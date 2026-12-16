package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealth(t *testing.T) {
	for _, testCase := range []struct {
		name string
		err  error
		code int
		body string
	}{
		{"ready", nil, http.StatusOK, `{"status":"ready"}`},
		{"unavailable", errors.New("private connection details"), http.StatusServiceUnavailable, `{"status":"unavailable"}`},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			called := false
			handler := health(func(operationContext context.Context) error {
				called = true
				deadline, ok := operationContext.Deadline()
				if !ok || time.Until(deadline) > 3*time.Second {
					t.Fatal("database ping requires a bounded deadline")
				}
				return testCase.err
			})
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))
			if !called || response.Code != testCase.code || response.Body.String() != testCase.body {
				t.Fatalf("ping called = %v, response = %d %q", called, response.Code, response.Body.String())
			}
			if response.Header().Get("Content-Type") != "application/json" {
				t.Fatal("expected a JSON response")
			}
		})
	}
}
