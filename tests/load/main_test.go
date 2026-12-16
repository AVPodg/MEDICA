package main

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestBookingConflicts(t *testing.T) {
	var booked atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" && booked.CompareAndSwap(false, true) {
			w.WriteHeader(201)
			return
		}
		w.WriteHeader(409)
	}))
	defer srv.Close()
	for _, name := range []string{"booking", "schedule"} {
		s, err := makeScenario(srv.URL, name, 1, 1, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		r := measure(s, name, 3, 150*time.Millisecond)
		if r.Requests == 0 || r.RPS <= 0 || r.P95ms <= 0 {
			t.Fatal(r)
		}
		if name == "booking" && (r.Success != 1 || r.Conflicts409 != r.Requests-1 || r.Unexpected != 0) {
			t.Fatal(r)
		}
		if name == "schedule" && (r.UnexpectedFraction != 1 || r.Conflicts409 != 0) {
			t.Fatal(r)
		}
	}
}
