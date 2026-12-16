package main

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"log"
	"path/filepath"

	"github.com/AVPodg/MEDICA/db/migration"
)

//go:embed sql/prepare_session.sql
var prepareMigrationSession string

const migrationLockID int64 = 0x4d4544494341

func applyPendingMigrations(operationContext context.Context, connection *sql.Conn, directory string) error {
	files, err := migration.List(directory)
	if err != nil {
		return err
	}

	if _, err := connection.ExecContext(operationContext, sqlLockMigrations, migrationLockID); err != nil {
		return fmt.Errorf("lock migrations: %w", err)
	}
	defer connection.ExecContext(context.WithoutCancel(operationContext), sqlUnlockMigrations, migrationLockID)

	if _, err := connection.ExecContext(operationContext, prepareMigrationSession); err != nil {
		return fmt.Errorf("prepare migration session: %w", err)
	}
	for _, file := range files {
		applied, err := versionApplied(operationContext, connection, file.Version)
		if err != nil {
			return fmt.Errorf("check %s: %w", file.Name, err)
		}
		if applied {
			continue
		}
		if err := applyMigration(operationContext, connection, directory, file); err != nil {
			return fmt.Errorf("apply %s: %w", file.Name, err)
		}
		log.Printf("applied %s", file.Name)
	}
	return nil
}

func versionApplied(operationContext context.Context, connection *sql.Conn, version int64) (bool, error) {
	query := sqlVersionApplied
	var applied bool
	err := connection.QueryRowContext(operationContext, query, version).Scan(&applied)
	return applied, err
}

func applyMigration(operationContext context.Context, connection *sql.Conn, directory string, file migration.File) error {
	transaction, err := connection.BeginTx(operationContext, nil)
	if err != nil {
		return err
	}
	defer transaction.Rollback()

	if err := migration.ExecuteFile(operationContext, transaction, filepath.Join(directory, file.Name)); err != nil {
		return err
	}
	recordVersion := sqlRecordVersion
	if _, err := transaction.ExecContext(operationContext, recordVersion, file.Version, file.Name); err != nil {
		return fmt.Errorf("record version: %w", err)
	}
	return transaction.Commit()
}
