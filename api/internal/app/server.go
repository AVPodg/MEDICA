package app

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/httpapi"
	"github.com/AVPodg/MEDICA/api/internal/reports"
	"github.com/AVPodg/MEDICA/api/internal/storage"
	_ "github.com/lib/pq"
)

func Run() {
	database, err := sql.Open("postgres", "")
	if err != nil {
		log.Fatal("invalid PostgreSQL connection configuration")
	}
	defer database.Close()
	database.SetMaxOpenConns(5)

	store := storage.NewPostgresStore(database)
	reportsDirectory := os.Getenv("MEDICA_REPORTS_DIR")
	if reportsDirectory == "" {
		reportsDirectory = "../db/reports"
	}
	reportSource, err := reports.NewPostgresReports(database, os.DirFS(reportsDirectory))
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:              ":8000",
		Handler:           httpapi.NewHandler(database.PingContext, store, reportSource),
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
