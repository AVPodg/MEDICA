package app

import (
	"database/sql"
	"errors"
	"net/http"
	"os"

	_ "github.com/lib/pq"

	"github.com/AVPodg/MEDICA/api/internal/config"
	"github.com/AVPodg/MEDICA/api/internal/handler"
	"github.com/AVPodg/MEDICA/api/internal/repository"
	"github.com/AVPodg/MEDICA/api/internal/service"
)

func Run() error {
	settings, err := config.Load()
	if err != nil {
		return err
	}
	database, err := sql.Open("postgres", settings.DatabaseDSN)
	if err != nil {
		return errors.New("invalid PostgreSQL connection configuration")
	}
	defer database.Close()
	database.SetMaxOpenConns(settings.DatabaseMaxOpenConnections)

	store := repository.NewPostgresStore(database)
	reportSource, err := repository.NewPostgresReports(database, os.DirFS(settings.ReportsDirectory))
	if err != nil {
		return err
	}
	directoryService := &service.Directory{Patients: store, Doctors: store, Specialties: store, Diagnoses: store}
	bookingService := service.NewBooking(store)
	clinicalService := service.NewClinical(store)
	reportService := service.NewReports(reportSource)
	httpHandler := handler.NewHandler(database.PingContext, directoryService, bookingService, clinicalService, reportService, service.NewSelf(store))

	server := &http.Server{
		Addr:              settings.HTTPAddress,
		Handler:           httpHandler,
		ReadTimeout:       settings.HTTPReadTimeout,
		WriteTimeout:      settings.HTTPWriteTimeout,
		IdleTimeout:       settings.HTTPIdleTimeout,
		ReadHeaderTimeout: settings.HTTPReadHeaderTimeout,
	}
	return server.ListenAndServe()
}
