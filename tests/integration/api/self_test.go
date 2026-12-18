package api

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func TestSelfContract(t *testing.T) {
	post := func(path, body string, status int) map[string]any {
		t.Helper()
		return requestJSON(t, "POST", "/self/"+path, body, status)
	}
	requestJSON(t, "POST", "/specialties", `{"name":"Therapy"}`, 201)
	for i := 1; i <= 3; i++ {
		requestJSON(t, "POST", "/doctors", fmt.Sprintf(`{"specialtyId":1,"fullName":"Doctor","licenseNumber":"D%d","active":%t}`, i, i < 3), 201)
	}
	post("register", `{"fullName":"Missing birth date"}`, 422)
	post("identify", `{}`, 422)
	post("identify", `{"recordNumber":"   "}`, 422)
	post("identify", `{"recordNumber":"UNKNOWN-CARD"}`, 404)
	register := func(name string) string {
		card := post("register", fmt.Sprintf(`{"fullName":"%s","birthDate":"1990-01-01"}`, name), 201)
		key := fmt.Sprintf(`{"recordNumber":%q}`, card["recordNumber"])
		opened := post("identify", key, 200)
		if opened["id"] != card["id"] || opened["fullName"] != name || opened["birthDate"] != "1990-01-01" {
			t.Fatal("wrong card")
		}
		return key
	}
	a, b := register("Anna"), register("Boris")
	if a == b {
		t.Fatal("duplicate number")
	}
	with := func(key, fields string) string { return strings.TrimSuffix(key, "}") + "," + fields + "}" }
	day := time.Now().UTC().AddDate(0, 0, 5).Format(time.DateOnly)
	at := func(hour string) string { return `"scheduledAt":"` + day + "T" + hour + `:00+03:00"` }
	book := func(key string, doctor int, hour string) string {
		return with(key, fmt.Sprintf(`"doctorId":%d,`, doctor)+at(hour))
	}
	slots := func(key string, doctor int) []any {
		return post("slots", with(key, fmt.Sprintf(`"doctorId":%d,"day":%q`, doctor, day)), 200)["slots"].([]any)
	}
	if times := slots(a, 1); len(times) != 24 || times[0] != "08:00" || times[23] != "19:30" {
		t.Fatal(times)
	}
	for _, hour := range []string{"07:30", "10:15", "20:00"} {
		post("appointments", book(a, 1, hour), 422)
	}
	post("appointments", with(book(a, 1, "10:00"), `"patientId":2`), 422)
	post("appointments", book(a, 3, "10:00"), 409)
	visit := post("appointments", book(a, 1, "10:00"), 201)
	path := fmt.Sprintf("appointments/%.0f/", visit["id"])
	if len(slots(a, 2)) != 23 || len(slots(b, 1)) != 23 || len(slots(b, 2)) != 24 {
		t.Fatal("wrong availability")
	}
	if got := post("appointments", book(a, 2, "10:00"), 409); got["code"] != "patient_busy" {
		t.Fatal(got)
	}
	post(path+"cancel", b, 404)
	post(path+"reschedule", with(b, at("11:00")), 404)
	post("slots", with(b, fmt.Sprintf(`"doctorId":1,"day":%q,"appointmentId":%.0f`, day, visit["id"])), 404)
	if len(post("appointments/list", b, 200)["items"].([]any)) != 0 {
		t.Fatal("another patient's visit")
	}
	post(path+"reschedule", with(a, at("11:00")), 200)
	post("appointments", book(b, 1, "10:00"), 201)
	post(path+"cancel", a, 200)
	post(path+"cancel", a, 409)
	post("appointments", book(b, 1, "11:00"), 201)
	items := post("appointments/list", a, 200)["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["status"] != "cancelled" {
		t.Fatal(items)
	}

	// Оба клиента отправляют запросы в один и тот же интервал.
	results := make(chan int, 2)
	start := make(chan struct{})
	for _, key := range []string{a, b} {
		go func() {
			<-start
			response, err := client.Post(os.Getenv("MEDICA_TEST_API_URL")+"/self/appointments", "application/json", strings.NewReader(book(key, 1, "12:00")))
			if err != nil {
				results <- 0
				return
			}
			response.Body.Close()
			results <- response.StatusCode
		}()
	}
	close(start)
	counts := map[int]int{}
	for range 2 {
		counts[<-results]++
	}
	if counts[http.StatusCreated] != 1 || counts[http.StatusConflict] != 1 {
		t.Fatal(counts)
	}
}
