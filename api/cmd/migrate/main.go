package main

import (
	"context"
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	directory := os.Getenv("MIGRATIONS_DIR")
	if directory == "" {
		directory = "/migrations"
	}
	if err := runMigrations(context.Background(), directory); err != nil {
		log.Fatal(err)
	}
}

func runMigrations(operationContext context.Context, directory string) error {
	database, err := sql.Open("postgres", "")
	if err != nil {
		return err
	}
	defer database.Close()

	connection, err := database.Conn(operationContext)
	if err != nil {
		return err
	}
	defer connection.Close()

	appRole := os.Getenv("DB_APP_USER")
	if appRole == "" {
		appRole = "medica_app"
	}
	if _, err := connection.ExecContext(operationContext, "SELECT set_config('medica.app_role', $1, false)", appRole); err != nil {
		return err
	}
	if err := applyPendingMigrations(operationContext, connection, directory); err != nil {
		return err
	}
	return refreshApplicationAccess(operationContext, connection, appRole)
}
