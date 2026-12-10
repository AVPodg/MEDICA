package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	output := flag.String("out", "", "новый или пустой каталог результатов")
	reports := flag.String("reports", "/reports", "каталог SQL отчётов")
	indexes := flag.String("indexes", "/migrations/000015_report_indexes.up.sql", "миграция индексов")
	flag.Parse()
	if *output == "" || flag.NArg() != 0 {
		return fmt.Errorf("задайте -out и параметры подключения PG* к отдельной нагрузочной базе")
	}
	if entries, err := os.ReadDir(*output); err == nil && len(entries) != 0 {
		return fmt.Errorf("каталог результатов должен быть пустым")
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.MkdirAll(*output, 0755); err != nil {
		return err
	}
	database, err := sql.Open("postgres", "")
	if err != nil {
		return err
	}
	defer database.Close()
	transaction, err := database.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer transaction.Rollback()
	if _, err := transaction.ExecContext(ctx, "SET LOCAL lock_timeout = '5s'; SET LOCAL statement_timeout = '60s'"); err != nil {
		return err
	}
	metadata, err := readMetadata(ctx, transaction)
	if err != nil {
		return err
	}
	if metadata.Appointments < 100000 {
		return fmt.Errorf("нужен нагрузочный набор от 100000 приёмов; найдено %d", metadata.Appointments)
	}
	queries, err := loadQueries(ctx, transaction, *reports)
	if err != nil {
		return err
	}
	if _, err := transaction.ExecContext(ctx, `DROP INDEX IF EXISTS appointment_doctor_period_idx;
        DROP INDEX IF EXISTS appointment_completed_period_idx;
        DROP INDEX IF EXISTS weekly_workload_specialty_period_idx;
        ANALYZE appointment; ANALYZE doctor; ANALYZE patient; ANALYZE diagnosis;
        ANALYZE appointment_diagnosis; ANALYZE weekly_doctor_workload;`); err != nil {
		return err
	}
	before, err := measurePhase(ctx, transaction, queries, filepath.Join(*output, "before"))
	if err != nil {
		return err
	}
	script, err := os.ReadFile(*indexes)
	if err != nil {
		return err
	}
	body := strings.TrimPrefix(strings.TrimSuffix(strings.TrimSpace(string(script)), "COMMIT;"), "BEGIN;")
	if _, err := transaction.ExecContext(ctx, body); err != nil {
		return err
	}
	after, err := measurePhase(ctx, transaction, queries, filepath.Join(*output, "after"))
	if err != nil {
		return err
	}
	for index := range before {
		if before[index].ResultSHA256 != after[index].ResultSHA256 {
			return fmt.Errorf("результат запроса %s изменился после индексов", before[index].Name)
		}
	}
	if err := transaction.QueryRowContext(ctx, `SELECT
        pg_relation_size('appointment_doctor_period_idx'),
        pg_relation_size('appointment_completed_period_idx'),
        pg_relation_size('weekly_workload_specialty_period_idx')`).Scan(
		&metadata.ScheduleIndexBytes, &metadata.CompletedIndexBytes, &metadata.WorkloadIndexBytes); err != nil {
		return err
	}
	if err := transaction.Rollback(); err != nil {
		return err
	}
	return writeSummary(*output, metadata, before, after)
}
