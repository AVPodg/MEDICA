package repository

import (
	"context"
	"database/sql"
	"strings"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

type PostgresStore struct{ database *sql.DB }

type rowScanner interface{ Scan(...any) error }

func NewPostgresStore(database *sql.DB) *PostgresStore {
	return &PostgresStore{database: database}
}

func sqlOrder(sortField string, columns map[string]string) string {
	field := strings.TrimPrefix(sortField, "-")
	column, exists := columns[field]
	if !exists {
		return columns["id"]
	}
	order := column
	if strings.HasPrefix(sortField, "-") {
		order += " DESC"
	}
	if field != "id" {
		order += ", " + columns["id"]
	}
	return order
}

func searchPattern(search string) string {
	escaped := strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(search)
	return "%" + escaped + "%"
}

func queryPage[T any](
	ctx context.Context,
	database *sql.DB,
	query string,
	countQuery string,
	options model.ListOptions,
	scan func(rowScanner) (T, error),
	arguments ...any,
) (model.Page[T], error) {
	page := model.Page[T]{Items: []T{}, Limit: options.Limit, Offset: options.Offset}
	transaction, err := database.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return page, err
	}
	defer transaction.Rollback()
	if err := transaction.QueryRowContext(ctx, countQuery, arguments...).Scan(&page.Total); err != nil {
		return page, err
	}
	arguments = append(arguments, options.Limit, options.Offset)
	rows, err := transaction.QueryContext(ctx, query, arguments...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return page, err
		}
		page.Items = append(page.Items, item)
	}
	if err := rows.Err(); err != nil {
		return page, err
	}
	return page, transaction.Commit()
}

func (store *PostgresStore) deleteRecord(ctx context.Context, query string, id int64) (returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	result, err := store.database.ExecContext(ctx, query, id)
	if err != nil {
		return databaseError(err, true)
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		return model.ErrNotFound
	}
	return err
}
