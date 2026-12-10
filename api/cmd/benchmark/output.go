package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type benchmarkMetadata struct {
	Database            string
	PostgreSQL          string
	Appointments        int
	Completed           int
	Patients            int
	Prescriptions       int
	SharedBuffers       string
	WorkMem             string
	ScheduleIndexBytes  int64
	CompletedIndexBytes int64
	WorkloadIndexBytes  int64
}

func readMetadata(ctx context.Context, transaction *sql.Tx) (benchmarkMetadata, error) {
	var metadata benchmarkMetadata
	err := transaction.QueryRowContext(ctx, `SELECT current_database(), version(),
        (SELECT count(*) FROM appointment),
        (SELECT count(*) FROM appointment WHERE status = 'completed'),
        (SELECT count(*) FROM patient), (SELECT count(*) FROM prescription),
        current_setting('shared_buffers'), current_setting('work_mem')`).Scan(
		&metadata.Database, &metadata.PostgreSQL, &metadata.Appointments, &metadata.Completed,
		&metadata.Patients, &metadata.Prescriptions, &metadata.SharedBuffers, &metadata.WorkMem)
	return metadata, err
}

func writeJSON(path string, value any) error {
	content, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(content, '\n'), 0644)
}

func writeSummary(output string, metadata benchmarkMetadata, before, after []measurement) error {
	if err := writeJSON(filepath.Join(output, "summary.json"), struct {
		Environment benchmarkMetadata
		Before      []measurement
		After       []measurement
	}{metadata, before, after}); err != nil {
		return err
	}
	var report strings.Builder
	fmt.Fprintf(&report, "# Измерения этапа 09.3\n\nБаза `%s`, приёмов %d, завершённых %d, пациентов %d, назначений %d.\n\n", metadata.Database, metadata.Appointments, metadata.Completed, metadata.Patients, metadata.Prescriptions)
	fmt.Fprintf(&report, "PostgreSQL: %s. Shared buffers: %s, work_mem: %s.\n\n", metadata.PostgreSQL, metadata.SharedBuffers, metadata.WorkMem)
	report.WriteString("Один прогрев и пять запусков каждого запроса в каждой фазе. В таблице — медиана времени выполнения и буферы соответствующего запуска. Кеш прогрет; сервер и ОС не перезапускались.\n\n")
	report.WriteString("| Запрос | До, мс | После, мс | Hit/read до | Hit/read после | Результат совпал |\n| --- | ---: | ---: | --- | --- | --- |\n")
	for index, old := range before {
		updated := after[index]
		match := "да, SHA-256"
		if old.ResultSHA256 == "" {
			match = "запись откатывается"
		}
		fmt.Fprintf(&report, "| %s | %.3f | %.3f | %d/%d | %d/%d | %s |\n", old.Name, old.MedianMS, updated.MedianMS, old.SharedHit, old.SharedRead, updated.SharedHit, updated.SharedRead, match)
	}
	fmt.Fprintf(&report, "\nРазмеры новых индексов: расписание — %d байт, завершённые приёмы — %d байт, недельная сводка — %d байт.\n\n", metadata.ScheduleIndexBytes, metadata.CompletedIndexBytes, metadata.WorkloadIndexBytes)
	for index, old := range before {
		fmt.Fprintf(&report, "## %s\n\nДо: %s.\n\nПосле: %s.\n\n", old.Name, old.Scans, after[index].Scans)
	}
	report.WriteString("SQL, параметры, контрольные суммы и условия сохранены в summary.json. Полные планы пяти запусков — в before/ и after/. Экспериментальные индексы и пробные вставки отменены; исходное состояние индексов восстановлено ROLLBACK. Значения последовательностей после вставок могут увеличиться.\n")
	if err := os.WriteFile(filepath.Join(output, "comparison.md"), []byte(report.String()), 0644); err != nil {
		return err
	}
	fmt.Println("Планы, параметры и таблица сохранены в", output)
	return nil
}
