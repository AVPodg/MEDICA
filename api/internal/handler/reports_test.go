package handler

import (
	"context"
	"net/http"
	"os"
	"reflect"
	"testing"

	"github.com/AVPodg/MEDICA/api/internal/model"
	"github.com/AVPodg/MEDICA/api/internal/repository"
	"github.com/AVPodg/MEDICA/api/internal/service"
	"github.com/AVPodg/MEDICA/api/internal/testsupport"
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
	testsupport.RequestJSON(t, mux, "GET", "/reports/weekly-workload?specialtyId=2&from=2030-01-07&to=2030-01-14&limit=1&offset=2", "", 200)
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
		testsupport.RequestJSON(t, mux, "GET", path, "", 422)
	}
	testsupport.RequestJSON(t, mux, "GET", "/reports/unknown", "", 404)
}

func TestPostgresReports(t *testing.T) {
	database := testsupport.ClinicalDatabase(t)
	_, err := database.Exec(`
  INSERT INTO appointment(patient_id,doctor_id,scheduled_at,duration_minutes) VALUES
    (1,1,'2030-01-07T10:00:00+03:00',30),
    (1,1,'2030-01-07T11:00:00+03:00',30),
    (1,1,'2030-01-07T12:00:00+03:00',20),
    (1,1,'2030-01-15T10:00:00+03:00',30),
    (1,1,'2030-01-16T10:00:00+03:00',30),
    (1,1,'2030-03-01T10:00:00+03:00',30),
    (1,1,'2030-03-02T10:00:00+03:00',30),
    (1,1,'2030-03-03T10:00:00+03:00',30);
  SELECT close_visit(2,'Done','[]','[]');
  SELECT close_visit(3,'Done','[]','[]');
  SELECT cancel(4);
  SELECT close_visit(appointment_id,'Done','[{"diagnosis_id":1,"is_primary":true}]',
    '[{"medication_name":"M","single_dose":1,"dose_unit":"mg","times_per_day":1,"duration_days":1}]')
  FROM appointment WHERE appointment_id>=5;
  REFRESH MATERIALIZED VIEW weekly_doctor_workload;`)
	if err != nil {
		t.Fatal(err)
	}
	source, err := repository.NewPostgresReports(database, os.DirFS("../../../db/reports"))
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	RegisterReports(mux, service.NewReports(source))
	period := "specialtyId=1&from=2030-01-01T00:00:00%2B03:00&to=2030-04-01T00:00:00%2B03:00"
	weekly := testsupport.RequestJSON(t, mux, "GET", "/reports/weekly-workload?specialtyId=1&from=2030-01-07&to=2030-01-14", "", 200)
	expectedWeekly := []any{[]any{"2030-01-07", float64(1), "Doctor", float64(1), "Therapy", float64(3), float64(2), float64(1), 1.0 / 3, float64(60), float64(1)}}
	if !reflect.DeepEqual(weekly["rows"], expectedWeekly) {
		t.Fatal(weekly)
	}
	monthly := testsupport.RequestJSON(t, mux, "GET", "/reports/monthly-diagnoses?"+period, "", 200)
	expectedMonthly := []any{
		[]any{"2030-01-01", float64(1), "J06.9", "Diagnosis", float64(2), nil},
		[]any{"2030-02-01", float64(1), "J06.9", "Diagnosis", float64(0), float64(-2)},
		[]any{"2030-03-01", float64(1), "J06.9", "Diagnosis", float64(3), float64(3)},
	}
	if !reflect.DeepEqual(monthly["rows"], expectedMonthly) {
		t.Fatal(monthly)
	}
	secondPage := testsupport.RequestJSON(t, mux, "GET", "/reports/monthly-diagnoses?"+period+"&limit=1&offset=1", "", 200)
	if secondPage["total"] != float64(3) || !reflect.DeepEqual(secondPage["rows"], []any{expectedMonthly[1]}) {
		t.Fatal(secondPage)
	}
	for _, report := range []struct {
		path  string
		total float64
	}{
		{"/reports/doctor-schedule?doctorId=1&from=2030-01-07T00:00:00Z&to=2030-01-08T00:00:00Z", 3},
		{"/reports/patient-history?patientId=1", 9},
		{"/reports/without-booking?asOf=2031-01-01T00:00:00Z", 1},
		{"/reports/without-conclusion", 1},
		{"/reports/frequent-diagnoses?" + period + "&minimum=2", 1},
		{"/reports/prescriptions?" + period + "&medication=M", 5},
		{"/reports/prescriptions?" + period + "&medication=missing", 0},
		{"/reports/frequent-diagnoses?specialtyId=2&from=2030-01-01T00:00:00Z&to=2030-04-01T00:00:00Z", 0},
	} {
		actual := testsupport.RequestJSON(t, mux, "GET", report.path, "", 200)
		if actual["total"] != report.total {
			t.Fatal(report.path, actual)
		}
		if report.total == 0 && len(actual["rows"].([]any)) != 0 {
			t.Fatal(actual)
		}
	}
	history := testsupport.RequestJSON(t, mux, "GET", "/reports/patient-history?patientId=1", "", 200)
	legacy := history["rows"].([]any)[8].([]any)
	if legacy[7] != nil || legacy[8] != nil || legacy[9] != nil {
		t.Fatal(history)
	}
	testsupport.RequestJSON(t, mux, "GET", "/reports/patient-history?patientId=999", "", 404)
	testsupport.RequestJSON(t, mux, "GET", "/reports/weekly-workload?specialtyId=999&from=2030-01-07&to=2030-01-14", "", 404)
}
