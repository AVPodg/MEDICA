package runner

import (
	"context"
	"database/sql"
	"os"

	_ "github.com/lib/pq"
)

func Run(ctx context.Context) error {
	directory := os.Getenv("MIGRATIONS_DIR")
	if directory == "" {
		directory = "/migrations"
	}
	return runMigrations(ctx, directory)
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
	if _, err := connection.ExecContext(operationContext, sqlConfigureRole, appRole); err != nil {
		return err
	}
	if err := applyPendingMigrations(operationContext, connection, directory); err != nil {
		return err
	}
	return refreshApplicationAccess(operationContext, connection, appRole)
}
