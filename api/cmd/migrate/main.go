package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

const (
	defaultMigrationDirectory = "/migrations"
	defaultApplicationRole    = "medica_app"
)

func main() {
	directory := os.Getenv("MIGRATIONS_DIR")
	if directory == "" {
		directory = defaultMigrationDirectory
	}
	applicationRole := os.Getenv("DB_APP_USER")
	if applicationRole == "" {
		applicationRole = defaultApplicationRole
	}
	if err := runMigrations(context.Background(), directory, applicationRole); err != nil {
		log.Fatal(err)
	}
}

func runMigrations(operationContext context.Context, directory, applicationRole string) error {
	database, err := sql.Open("postgres", "")
	if err != nil {
		return fmt.Errorf("open migration database: %w", err)
	}
	defer database.Close()

	connection, err := database.Conn(operationContext)
	if err != nil {
		return fmt.Errorf("open migration session: %w", err)
	}
	defer connection.Close()

	if _, err := connection.ExecContext(operationContext, "SELECT set_config('medica.app_role', $1, false)", applicationRole); err != nil {
		return fmt.Errorf("set application role for migrations: %w", err)
	}
	if err := applyPendingMigrations(operationContext, connection, directory); err != nil {
		return err
	}
	return refreshApplicationAccess(operationContext, connection, applicationRole)
}
