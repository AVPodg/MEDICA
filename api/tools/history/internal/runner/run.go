package runner

import (
	"context"
	"database/sql"
	"flag"
	"fmt"

	_ "github.com/lib/pq"
)

func Run(ctx context.Context, arguments []string) error {
	flags := flag.NewFlagSet("history", flag.ContinueOnError)
	migrations := flags.String("migrations", "/migrations", "каталог миграций")
	scripts := flags.String("scripts", "/history", "каталог prepare.sql и verify.sql")
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("используйте параметры PG* для отдельной копии ЛР2")
	}
	database, err := sql.Open("postgres", "")
	if err == nil {
		defer database.Close()
		err = upgradeHistory(ctx, database, *migrations, *scripts)
	}
	return err
}
