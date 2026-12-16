package runner

import (
	"context"
	"database/sql"
	"fmt"
)

func refreshApplicationAccess(operationContext context.Context, connection *sql.Conn, appRole string) error {
	var installed bool
	if err := connection.QueryRowContext(operationContext,
		sqlAccessFunctionExists).Scan(&installed); err != nil {
		return err
	}
	if !installed {
		return nil
	}
	if _, err := connection.ExecContext(operationContext, sqlConfigureAccess, appRole); err != nil {
		return fmt.Errorf("configure application access: %w", err)
	}
	return nil
}
