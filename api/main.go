package main

import (
	"context"
	"database/sql"
	"io"
	"log"
	"net/http"
	"time"

	_ "github.com/lib/pq"
)

func health(ping func(context.Context) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if err := ping(ctx); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			io.WriteString(w, `{"status":"unavailable"}`)
			return
		}
		io.WriteString(w, `{"status":"ready"}`)
	}
}

func main() {
	// lib/pq reads the PG* connection settings supplied by Compose.
	db, err := sql.Open("postgres", "")
	if err != nil {
		log.Fatal("invalid PostgreSQL connection configuration")
	}
	defer db.Close()
	db.SetMaxOpenConns(5)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health(db.PingContext))
	server := &http.Server{
		Addr:              ":8000",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
