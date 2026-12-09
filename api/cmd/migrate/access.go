package main

import (
	"context"
	"database/sql"
	"fmt"
)

func refreshApplicationAccess(operationContext context.Context, connection *sql.Conn, appRole string) error {
	var installed bool
	if err := connection.QueryRowContext(operationContext,
		"SELECT to_regprocedure('public.configure_app_access(name)') IS NOT NULL").Scan(&installed); err != nil {
		return err
	}
	if !installed {
		return nil
	}
	if _, err := connection.ExecContext(operationContext, "SELECT public.configure_app_access($1::name)", appRole); err != nil {
		return fmt.Errorf("configure application access: %w", err)
	}
	return nil
}
