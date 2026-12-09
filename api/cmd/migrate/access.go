package main

import (
	"context"
	"database/sql"
	"fmt"
)

func refreshApplicationAccess(operationContext context.Context, connection *sql.Conn, applicationRole string) error {
	var accessPolicyInstalled bool
	if err := connection.QueryRowContext(operationContext,
		"SELECT to_regprocedure('public.configure_app_access(name)') IS NOT NULL").Scan(&accessPolicyInstalled); err != nil {
		return fmt.Errorf("check application access policy: %w", err)
	}
	if !accessPolicyInstalled {
		return nil
	}
	if _, err := connection.ExecContext(operationContext, "SELECT public.configure_app_access($1::name)", applicationRole); err != nil {
		return fmt.Errorf("configure application access: %w", err)
	}
	return nil
}
