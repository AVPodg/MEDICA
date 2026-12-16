package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type scenario struct {
	method, endpoint string
	body             []byte
}

func makeScenario(base, name string, doctor, patient int64, slot time.Time) (scenario, error) {
	u, err := url.Parse(strings.TrimRight(base, "/"))
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return scenario{}, fmt.Errorf("укажите -url тестового API без учётных данных и параметров")
	}
	switch name {
	case "schedule":
		q := url.Values{"doctorId": {fmt.Sprint(doctor)}, "from": {slot.Format(time.RFC3339)}, "to": {slot.Add(24 * time.Hour).Format(time.RFC3339)}}
		return scenario{method: "GET", endpoint: u.String() + "/reports/doctor-schedule?" + q.Encode()}, nil
	case "booking":
		body, err := json.Marshal(map[string]any{"doctorId": doctor, "patientId": patient, "scheduledAt": slot, "duration": 30})
		return scenario{method: "POST", endpoint: u.String() + "/appointments", body: body}, err
	default:
		return scenario{}, fmt.Errorf("выберите -scenario schedule или booking")
	}
}

func (s scenario) request(client *http.Client) int {
	req, err := http.NewRequest(s.method, s.endpoint, bytes.NewReader(s.body))
	if err != nil {
		return 0
	}
	if s.method == "POST" {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := client.Do(req)
	if err != nil {
		return 0
	}
	defer res.Body.Close()
	if _, err := io.Copy(io.Discard, res.Body); err != nil {
		return 0
	}
	return res.StatusCode
}

type result struct {
	Scenario                                             string
	Clients, Requests, Success, Conflicts409, Unexpected int
	Seconds, RPS, P95ms, UnexpectedFraction              float64
}

func measure(s scenario, name string, clients int, duration time.Duration) result {
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	type sample struct {
		code    int
		elapsed time.Duration
	}
	samples := make(chan sample, clients)
	start := time.Now()
	deadline := start.Add(duration)
	var workers sync.WaitGroup
	for range clients {
		workers.Go(func() {
			for time.Now().Before(deadline) {
				now := time.Now()
				code := s.request(client)
				samples <- sample{code, time.Since(now)}
			}
		})
	}
	go func() { workers.Wait(); close(samples) }()
	r := result{Scenario: name, Clients: clients}
	// Fixed-size histogram with 100 microsecond buckets up to the client timeout.
	buckets := make([]int, 100001)
	for v := range samples {
		r.Requests++
		bucket := (v.elapsed + 100*time.Microsecond - 1) / (100 * time.Microsecond)
		buckets[min(int(bucket), len(buckets)-1)]++
		switch {
		case s.method == "GET" && v.code == 200, s.method == "POST" && v.code == 201:
			r.Success++
		case s.method == "POST" && v.code == 409:
			r.Conflicts409++
		default:
			r.Unexpected++
		}
	}
	r.Seconds = time.Since(start).Seconds()
	r.RPS = float64(r.Requests) / r.Seconds
	r.UnexpectedFraction = float64(r.Unexpected) / float64(max(1, r.Requests))
	remaining := (95*r.Requests + 99) / 100
	for i, n := range buckets {
		remaining -= n
		if remaining <= 0 {
			r.P95ms = float64(i) / 10
			break
		}
	}
	return r
}

func main() {
	base := flag.String("url", "", "адрес тестового API")
	name := flag.String("scenario", "schedule", "schedule или booking (создаёт запись)")
	clients := flag.Int("clients", 4, "число клиентов")
	duration := flag.Duration("duration", 10*time.Second, "длительность")
	doctor := flag.Int64("doctor", 1, "ID врача")
	patient := flag.Int64("patient", 1, "ID пациента")
	start := flag.String("start", "2030-01-07T08:00:00+03:00", "начало суток или свободного слота RFC3339")
	output := flag.String("out", filepath.Join("results", time.Now().UTC().Format("20060102T150405.000000000Z")), "новый каталог результатов")
	flag.Parse()
	if *clients < 1 || *clients > 1000 || *duration < time.Millisecond || *doctor < 1 || *patient < 1 || flag.NArg() != 0 {
		log.Fatal("проверьте параметры, используйте -help")
	}
	slot, err := time.Parse(time.RFC3339, *start)
	if err != nil {
		log.Fatal(err)
	}
	s, err := makeScenario(*base, *name, *doctor, *patient, slot)
	if err != nil {
		log.Fatal(err)
	}
	if err = os.MkdirAll(filepath.Dir(*output), 0755); err != nil {
		log.Fatal(err)
	}
	if err = os.Mkdir(*output, 0755); err != nil {
		log.Fatal(err)
	}
	r := measure(s, *name, *clients, *duration)
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(*output, "summary.json"), append(data, '\n'), 0644); err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(data))
	if r.Unexpected != 0 || r.Requests == 0 || (*name == "booking" && r.Success != 1) {
		log.Fatal("проверьте ошибки и наличие одного успешного бронирования свободного слота")
	}
}
