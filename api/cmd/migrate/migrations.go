package main

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"log"
)

//go:embed prepare_session.sql
var prepareMigrationSessionSQL string

const migrationLockID int64 = 0x4d4544494341

func applyPendingMigrations(operationContext context.Context, connection *sql.Conn, directory string) error {
	files, err := listMigrationFiles(directory)
	if err != nil {
		return err
	}

	if _, err := connection.ExecContext(operationContext, "SELECT pg_advisory_lock($1)", migrationLockID); err != nil {
		return fmt.Errorf("lock migrations: %w", err)
	}
	defer connection.ExecContext(context.WithoutCancel(operationContext), "SELECT pg_advisory_unlock($1)", migrationLockID)

	if _, err := connection.ExecContext(operationContext, prepareMigrationSessionSQL); err != nil {
		return fmt.Errorf("prepare migration session: %w", err)
	}
	for _, file := range files {
		applied, err := isMigrationApplied(operationContext, connection, file.version)
		if err != nil {
			return fmt.Errorf("check %s: %w", file.name, err)
		}
		if applied {
			continue
		}
		if err := applyMigration(operationContext, connection, directory, file); err != nil {
			return fmt.Errorf("apply %s: %w", file.name, err)
		}
		log.Printf("applied %s", file.name)
	}
	return nil
}

func isMigrationApplied(operationContext context.Context, connection *sql.Conn, version int64) (bool, error) {
	const query = "SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)"
	var applied bool
	err := connection.QueryRowContext(operationContext, query, version).Scan(&applied)
	return applied, err
}

func applyMigration(operationContext context.Context, connection *sql.Conn, directory string, file migrationFile) error {
	script, err := readMigrationSQL(directory, file.name)
	if err != nil {
		return err
	}

	transaction, err := connection.BeginTx(operationContext, nil)
	if err != nil {
		return fmt.Errorf("begin migration transaction: %w", err)
	}
	defer transaction.Rollback()

	if _, err := transaction.ExecContext(operationContext, "SELECT pg_temp.execute_migration_body($1)", script); err != nil {
		return fmt.Errorf("execute migration SQL: %w", err)
	}
	const recordAppliedMigration = "INSERT INTO schema_migrations (version, filename) VALUES ($1, $2)"
	if _, err := transaction.ExecContext(operationContext, recordAppliedMigration, file.version, file.name); err != nil {
		return fmt.Errorf("record version: %w", err)
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("commit migration: %w", err)
	}
	return nil
}
