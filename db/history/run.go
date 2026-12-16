package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	_ "github.com/lib/pq"
)

func Run(ctx context.Context, arguments []string) error {
	flags := flag.NewFlagSet("history", flag.ContinueOnError)
	migrations := flags.String("migrations", "/migrations", "каталог миграций")
	output := flags.String("out", filepath.Join("results", time.Now().UTC().Format("20060102T150405.000000000Z")), "каталог протокола")
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("используйте параметры PG* для отдельной копии ЛР2")
	}
	if err := os.MkdirAll(*output, 0755); err != nil {
		return err
	}
	logFile, err := os.OpenFile(filepath.Join(*output, "history.log"), os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	defer logFile.Close()
	database, err := sql.Open("postgres", "")
	if err == nil {
		defer database.Close()
		err = upgradeHistory(ctx, database, *migrations, io.MultiWriter(os.Stdout, logFile))
	}
	if err != nil {
		fmt.Fprintln(logFile, err)
	}
	return err
}
