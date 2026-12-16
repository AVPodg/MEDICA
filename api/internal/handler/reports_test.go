package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AVPodg/MEDICA/api/internal/model"
	"github.com/AVPodg/MEDICA/api/internal/service"
)

type reportStub struct{ request model.ReportRequest }

func (stub *reportStub) QueryReport(_ context.Context, request model.ReportRequest) (model.Report, error) {
	stub.request = request
	return model.Report{Columns: []string{"weekStart", "doctorId", "doctorName", "specialtyId", "specialtyName", "totalAppointments", "completedAppointments", "cancelledAppointments", "cancellationRate", "bookedMinutes", "workloadRank"}, Rows: [][]any{{"2030-01-07", int64(1), "Doctor", int64(1), "Therapy", int64(3), int64(2), int64(1), 1.0 / 3, int64(60), int64(1)}}, Total: 1, Limit: request.Limit, Offset: request.Offset}, nil
}

func TestReportParameters(t *testing.T) {
	stub := &reportStub{}
	mux := http.NewServeMux()
	RegisterReports(mux, service.NewReports(stub))
	requestJSON(t, mux, "GET", "/reports/weekly-workload?specialtyId=2&from=2030-01-07&to=2030-01-14&limit=1&offset=2", "", 200)
	if stub.request.SpecialtyID != 2 || stub.request.Limit != 1 || stub.request.Offset != 2 || stub.request.From.Format("2006-01-02") != "2030-01-07" {
		t.Fatal(stub.request)
	}
	for _, path := range []string{
		"/reports/doctor-schedule?doctorId=1&from=2030-01-01T00:00:00Z",
		"/reports/monthly-diagnoses?specialtyId=1&from=2030-03-01T00:00:00Z&to=2030-01-01T00:00:00Z",
		"/reports/weekly-workload?specialtyId=1&from=2030-01-08&to=2030-01-14",
		"/reports/without-booking?asOf=2030-01-01T00:00:00",
		"/reports/without-conclusion?unknown=1",
		"/reports/prescriptions?specialtyId=1&from=2030-01-01T00:00:00Z&to=2030-04-01T00:00:00Z",
	} {
		requestJSON(t, mux, "GET", path, "", 422)
	}
	requestJSON(t, mux, "GET", "/reports/unknown", "", 404)
}

func requestJSON(t *testing.T, handler http.Handler, method, path, body string, status int) map[string]any {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != status {
		t.Fatalf("%s %s: got %d %s, want %d", method, path, response.Code, response.Body, status)
	}
	if status == 204 {
		if response.Body.Len() != 0 {
			t.Fatal("204 must have no body")
		}
		return nil
	}
	var result map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result
}
