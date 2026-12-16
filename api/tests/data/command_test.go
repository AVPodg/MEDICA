package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"testing"
)

func TestDataCommand(t *testing.T) {
	if len(flag.Args()) == 0 {
		t.Skip("manual data preparation: pass -args generate, check or load")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx, flag.Args()); err != nil {
		t.Fatal(err)
	}
}

func run(ctx context.Context, arguments []string) error {
	if len(arguments) == 0 {
		return fmt.Errorf("команды: generate -out КАТАЛОГ -count 1000 -seed 42 | check -dir КАТАЛОГ | load -dir КАТАЛОГ")
	}
	switch arguments[0] {
	case "generate":
		flags := flag.NewFlagSet("generate", flag.ContinueOnError)
		output := flags.String("out", "", "новый или пустой каталог для CSV")
		count := flags.Int("count", 1000, "число приёмов, от 10 до 1000000")
		seed := flags.Int64("seed", 42, "начальное значение генератора")
		if err := flags.Parse(arguments[1:]); err != nil {
			return err
		}
		if *output == "" || flags.NArg() != 0 {
			return fmt.Errorf("задайте -out и именованные параметры")
		}
		counts, err := Generate(*output, *count, *seed)
		if err != nil {
			return err
		}
		return printCounts("Файлы созданы", counts)
	case "check", "load":
		flags := flag.NewFlagSet(arguments[0], flag.ContinueOnError)
		directory := flags.String("dir", "", "каталог с шестью CSV-файлами")
		if err := flags.Parse(arguments[1:]); err != nil {
			return err
		}
		if *directory == "" || flags.NArg() != 0 {
			return fmt.Errorf("задайте -dir")
		}
		batch, err := Read(*directory)
		if err != nil {
			return err
		}
		if arguments[0] == "check" {
			return printCounts("Формат, поля и ссылки проверены", batch.Counts())
		}
		database, err := sql.Open("postgres", "")
		if err != nil {
			return fmt.Errorf("настройки PostgreSQL: %w", err)
		}
		defer database.Close()
		database.SetMaxOpenConns(1)
		counts, err := Import(ctx, database, batch, os.Stdout)
		if err != nil {
			return err
		}
		return printCounts("Партия зафиксирована; количества сверены с БД", counts)
	default:
		return fmt.Errorf("неизвестная команда %q", arguments[0])
	}
}

func printCounts(message string, counts Counts) error {
	fmt.Println(message)
	content, err := json.MarshalIndent(counts, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(content))
	fmt.Printf("Операционных строк: %d\n", counts.OperationalRows())
	return nil
}
