package runner

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"log"
)

//go:embed sql/prepare_session.sql
var prepareMigrationSession string

const migrationLockID int64 = 0x4d4544494341

func applyPendingMigrations(operationContext context.Context, connection *sql.Conn, directory string) error {
	files, err := listMigrationFiles(directory)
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
		applied, err := versionApplied(operationContext, connection, file.version)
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

func versionApplied(operationContext context.Context, connection *sql.Conn, version int64) (bool, error) {
	query := sqlVersionApplied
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
		return err
	}
	defer transaction.Rollback()

	if _, err := transaction.ExecContext(operationContext, sqlExecuteMigration, script); err != nil {
		return err
	}
	recordVersion := sqlRecordVersion
	if _, err := transaction.ExecContext(operationContext, recordVersion, file.version, file.name); err != nil {
		return fmt.Errorf("record version: %w", err)
	}
	return transaction.Commit()
}
