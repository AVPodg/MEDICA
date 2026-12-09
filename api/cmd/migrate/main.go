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

func runMigrations(ctx context.Context, directory string) error {
	db, err := sql.Open("postgres", "")
	if err != nil {
		return err
	}
	defer db.Close()

	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	appRole := os.Getenv("DB_APP_USER")
	if appRole == "" {
		appRole = "medica_app"
	}
	if _, err := conn.ExecContext(ctx, "SELECT set_config('medica.app_role', $1, false)", appRole); err != nil {
		return err
	}
	if err := applyPendingMigrations(ctx, conn, directory); err != nil {
		return err
	}
	return refreshApplicationAccess(ctx, conn, appRole)
}
