package migration

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"os"
)

//go:embed sql/prepare.sql
var prepare string

//go:embed sql/execute.sql
var execute string

// PostgreSQL disallows transaction control inside a function. Even an
// unexpected COMMIT in a script cannot commit the caller's transaction.
func Execute(ctx context.Context, tx *sql.Tx, script string) error {
	if _, err := tx.ExecContext(ctx, prepare); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, execute, withoutTransactionWrapper(script))
	return err
}

func ExecuteFile(ctx context.Context, tx *sql.Tx, path string) error {
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err = Execute(ctx, tx, string(body)); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}
