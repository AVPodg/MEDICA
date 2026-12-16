package repository

import (
	"context"
	"database/sql"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

func requireRecord(ctx context.Context, transaction *sql.Tx, query string, id int64) error {
	var exists bool
	if err := transaction.QueryRowContext(ctx, query, id).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return model.ErrNotFound
	}
	return nil
}
