package main

import (
	"context"
	"database/sql"
	"fmt"
)

// Reapply after every migration run, including when booking/clinical functions
// arrive later from another branch. No grants are made before migration 010 exists.
func refreshApplicationAccess(ctx context.Context, conn *sql.Conn, appRole string) error {
	var installed bool
	if err := conn.QueryRowContext(ctx,
		"SELECT to_regprocedure('public.configure_app_access(name)') IS NOT NULL").Scan(&installed); err != nil {
		return err
	}
	if !installed {
		return nil
	}
	if _, err := conn.ExecContext(ctx, "SELECT public.configure_app_access($1::name)", appRole); err != nil {
		return fmt.Errorf("configure application access: %w", err)
	}
	return nil
}
