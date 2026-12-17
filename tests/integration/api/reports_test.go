package api

import (
	"reflect"
	"strings"
	"testing"
)

func TestPostgresReports(t *testing.T) {
	period := "specialtyId=1&from=2030-01-01T00:00:00%2B03:00&to=2030-04-01T00:00:00%2B03:00"
	weekly := requestJSON(t, "GET", "/reports/weekly-workload?specialtyId=1&from=2030-01-07&to=2030-01-14", "", 200)
	expectedWeekly := []any{[]any{"2030-01-07", float64(1), "Doctor", float64(1), "Therapy", float64(3), float64(2), float64(1), 1.0 / 3, float64(60), float64(1)}}
	if !reflect.DeepEqual(weekly["rows"], expectedWeekly) {
		t.Fatal(weekly)
	}
	monthly := requestJSON(t, "GET", "/reports/monthly-diagnoses?"+period, "", 200)
	expectedMonthly := []any{
		[]any{"2030-01-01", float64(1), "J06.9", "Diagnosis", float64(2), nil},
		[]any{"2030-02-01", float64(1), "J06.9", "Diagnosis", float64(0), float64(-2)},
		[]any{"2030-03-01", float64(1), "J06.9", "Diagnosis", float64(3), float64(3)},
	}
	if !reflect.DeepEqual(monthly["rows"], expectedMonthly) {
		t.Fatal(monthly)
	}
	secondPage := requestJSON(t, "GET", "/reports/monthly-diagnoses?"+period+"&limit=1&offset=1", "", 200)
	if secondPage["total"] != float64(3) || !reflect.DeepEqual(secondPage["rows"], []any{expectedMonthly[1]}) {
		t.Fatal(secondPage)
	}
	for _, report := range []struct {
		path  string
		total float64
	}{
		{"/reports/weekly-workload?specialtyId=1&from=2030-01-07&to=2030-01-14", 1},
		{"/reports/monthly-diagnoses?" + period, 3},
		{"/reports/doctor-schedule?doctorId=1&from=2030-01-07T00:00:00Z&to=2030-01-08T00:00:00Z", 3},
		{"/reports/patient-history?patientId=1", 9},
		{"/reports/without-booking?asOf=2031-01-01T00:00:00Z", 1},
		{"/reports/without-conclusion", 1},
		{"/reports/frequent-diagnoses?" + period + "&minimum=2", 1},
		{"/reports/prescriptions?" + period + "&medication=M", 5},
		{"/reports/prescriptions?" + period + "&medication=missing", 0},
		{"/reports/frequent-diagnoses?specialtyId=2&from=2030-01-01T00:00:00Z&to=2030-04-01T00:00:00Z", 0},
	} {
		actual := requestJSON(t, "GET", report.path, "", 200)
		separator := "?"
		if strings.Contains(report.path, "?") {
			separator = "&"
		}
		page := requestJSON(t, "GET", report.path+separator+"limit=1&offset=1", "", 200)
		rows := actual["rows"].([]any)
		if page["total"] != report.total || !reflect.DeepEqual(page["rows"], rows[min(1, len(rows)):min(2, len(rows))]) {
			t.Fatal(report.path, page)
		}
		if actual["total"] != report.total {
			t.Fatal(report.path, actual)
		}
		if report.total == 0 && len(actual["rows"].([]any)) != 0 {
			t.Fatal(actual)
		}
	}
	history := requestJSON(t, "GET", "/reports/patient-history?patientId=1", "", 200)
	legacy := history["rows"].([]any)[8].([]any)
	if legacy[7] != nil || legacy[8] != nil || legacy[9] != nil {
		t.Fatal(history)
	}
	requestJSON(t, "GET", "/reports/patient-history?patientId=999", "", 404)
	requestJSON(t, "GET", "/reports/weekly-workload?specialtyId=999&from=2030-01-07&to=2030-01-14", "", 404)
}
