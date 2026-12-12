package main

import (
	"context"
	"database/sql"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/directory"
	_ "github.com/lib/pq"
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

func main() {
	database, err := sql.Open("postgres", "")
	if err != nil {
		log.Fatal("invalid PostgreSQL connection configuration")
	}
	defer database.Close()
	database.SetMaxOpenConns(5)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health(database.PingContext))
	store := directory.NewPostgresStore(database)
	directory.Register(mux, store)
	directory.RegisterAppointments(mux, store)
	directory.RegisterClinical(mux, store)
	reportsDirectory := os.Getenv("MEDICA_REPORTS_DIR")
	if reportsDirectory == "" {
		reportsDirectory = "../db/reports"
	}
	reports, err := directory.NewPostgresReports(database, os.DirFS(reportsDirectory))
	if err != nil {
		log.Fatal(err)
	}
	directory.RegisterReports(mux, reports)
	server := &http.Server{
		Addr:              ":8000",
		Handler:           directory.ProtectWrites(mux),
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
