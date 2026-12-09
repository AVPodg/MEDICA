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

const (
	listenAddress          = ":8000"
	maxDatabaseConnections = 5
	databasePingTimeout    = 3 * time.Second
	requestHeaderTimeout   = 5 * time.Second
)

func health(checkDatabase func(context.Context) error) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		pingContext, cancel := context.WithTimeout(request.Context(), databasePingTimeout)
		defer cancel()

		response.Header().Set("Content-Type", "application/json")
		response.Header().Set("Cache-Control", "no-store")
		if err := checkDatabase(pingContext); err != nil {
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
	database.SetMaxOpenConns(maxDatabaseConnections)

	routes := http.NewServeMux()
	routes.HandleFunc("GET /health", health(database.PingContext))
	server := &http.Server{
		Addr:              listenAddress,
		Handler:           routes,
		ReadHeaderTimeout: requestHeaderTimeout,
	}
	log.Fatal(server.ListenAndServe())
}
