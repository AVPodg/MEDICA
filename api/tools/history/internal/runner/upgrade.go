package runner

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const historyLockID int64 = 0x4d4544494341

func upgradeHistory(ctx context.Context, database *sql.DB, migrations, scripts string) error {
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
	if err := executeFile(ctx, transaction, filepath.Join(scripts, "prepare.sql")); err != nil {
		return err
	}
	files, err := filepath.Glob(filepath.Join(migrations, "*.up.sql"))
	if err != nil || len(files) < 2 {
		return fmt.Errorf("не найдены миграции: %s", migrations)
	}
	for _, file := range files {
		filename := filepath.Base(file)
		version, err := strconv.ParseInt(strings.SplitN(filename, "_", 2)[0], 10, 64)
		if err != nil {
			return fmt.Errorf("номер миграции %s: %w", filename, err)
		}
		if version == 1 {
			continue
		}
		if err := executeFile(ctx, transaction, file); err != nil {
			return err
		}
		if _, err := transaction.ExecContext(ctx,
			sqlRecordVersion, version, filename); err != nil {
			return err
		}
	}
	if err := executeFile(ctx, transaction, filepath.Join(scripts, "verify.sql")); err != nil {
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
		fmt.Printf("%s: сохранено строк %d\n", table, count)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if err := transaction.Commit(); err != nil {
		return err
	}
	fmt.Println("Обновление зафиксировано. Все исходные значения, ключи и связи сохранены; заключения не выдумывались.")
	return nil
}

func executeFile(ctx context.Context, transaction *sql.Tx, path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	body := strings.TrimPrefix(strings.TrimSuffix(strings.TrimSpace(string(content)), "COMMIT;"), "BEGIN;")
	if _, err := transaction.ExecContext(ctx, body); err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return nil
}
