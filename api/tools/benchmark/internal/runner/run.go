package runner

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func Run(ctx context.Context, arguments []string) error {
	flags := flag.NewFlagSet("benchmark", flag.ContinueOnError)
	output := flags.String("out", "", "новый или пустой каталог результатов")
	reports := flags.String("reports", "/reports", "каталог SQL отчётов")
	indexes := flags.String("indexes", "/migrations/000015_report_indexes.up.sql", "миграция индексов")
	scenario := flags.String("scenario", allScenarios, "сценарий: "+scenarioNames)
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	if !validScenario(*scenario) {
		return fmt.Errorf("неизвестный сценарий %q; доступны %s", *scenario, scenarioNames)
	}
	if *output == "" || flags.NArg() != 0 {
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
	if _, err := transaction.ExecContext(ctx, sqlPrepareBenchmarkSession); err != nil {
		return err
	}
	metadata, err := readMetadata(ctx, transaction)
	if err != nil {
		return err
	}
	if metadata.Appointments < 100000 {
		return fmt.Errorf("нужен нагрузочный набор от 100000 приёмов; найдено %d", metadata.Appointments)
	}
	queries, err := loadQueries(ctx, transaction, *reports, *scenario)
	if err != nil {
		return err
	}
	if _, err := transaction.ExecContext(ctx, sqlResetBenchmarkIndexes); err != nil {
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
	if err := transaction.QueryRowContext(ctx, sqlIndexSizes).Scan(
		&metadata.ScheduleIndexBytes, &metadata.CompletedIndexBytes, &metadata.WorkloadIndexBytes); err != nil {
		return err
	}
	if err := transaction.Rollback(); err != nil {
		return err
	}
	return writeSummary(*output, metadata, before, after)
}
