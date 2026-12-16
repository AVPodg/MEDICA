package main

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/AVPodg/MEDICA/db/migration"
)

//go:embed sql/prepare.sql
var prepareSQL string

//go:embed sql/verify.sql
var verifySQL string

const historyLockID int64 = 0x4d4544494341

func upgradeHistory(ctx context.Context, database *sql.DB, migrations string, out io.Writer) error {
	transaction, err := database.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer transaction.Rollback()
	if _, err := transaction.ExecContext(ctx, sqlLockHistory, historyLockID); err != nil {
		return err
	}
	if _, err := transaction.ExecContext(ctx, sqlPrepareHistorySession); err != nil {
		return err
	}
	role := os.Getenv("DB_APP_USER")
	if role == "" {
		role = "medica_app"
	}
	if _, err := transaction.ExecContext(ctx, sqlConfigureRole, role); err != nil {
		return err
	}
	if err := migration.Execute(ctx, transaction, prepareSQL); err != nil {
		return err
	}
	files, err := migration.List(migrations)
	if err != nil {
		return err
	}
	if len(files) < 2 || files[0].Version != 1 {
		return fmt.Errorf("missing initial migration or upgrades in %s", migrations)
	}
	for _, file := range files[1:] {
		if err := migration.ExecuteFile(ctx, transaction, filepath.Join(migrations, file.Name)); err != nil {
			return err
		}
		if _, err := transaction.ExecContext(ctx, sqlRecordVersion, file.Version, file.Name); err != nil {
			return err
		}
	}
	if err := migration.Execute(ctx, transaction, verifySQL); err != nil {
		return err
	}
	rows, err := transaction.QueryContext(ctx, sqlHistoryCounts)
	if err != nil {
		return err
	}
	for rows.Next() {
		var table string
		var count int
		if err := rows.Scan(&table, &count); err != nil {
			rows.Close()
			return err
		}
		fmt.Fprintf(out, "%s: сохранено строк %d\n", table, count)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if err := transaction.Commit(); err != nil {
		return err
	}
	fmt.Fprintln(out, "Обновление зафиксировано. Все исходные значения, ключи и связи сохранены; заключения не выдумывались.")
	return nil
}
