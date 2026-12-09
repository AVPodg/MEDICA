package directory

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"
)

type PostgresStore struct{ database *sql.DB }

func NewPostgresStore(database *sql.DB) *PostgresStore { return &PostgresStore{database: database} }

func databaseError(err error, deleting bool) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	var postgresError *pq.Error
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "23505":
			return ErrDuplicate
		case "23503":
			if deleting {
				return ErrLinked
			}
			return ErrNotFound
		}
	}
	return err
}

func readRecord(row interface{ Scan(...any) error }) (Record, error) {
	var data []byte
	if err := row.Scan(&data); err != nil {
		return nil, databaseError(err, false)
	}
	var record Record
	err := json.Unmarshal(data, &record)
	return record, err
}

func (s *PostgresStore) Get(ctx context.Context, name string, id int64) (Record, error) {
	r := resources[name]
	return readRecord(s.database.QueryRowContext(ctx, "SELECT "+r.selection()+" FROM "+r.Table+" WHERE "+r.ID+" = $1", id))
}

func (s *PostgresStore) List(ctx context.Context, name string, options ListOptions) (Page, error) {
	page := Page{Items: []Record{}, Limit: options.Limit, Offset: options.Offset}
	r := resources[name]
	tx, err := s.database.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return page, err
	}
	defer tx.Rollback()
	if specialty, ok := options.Filters["specialtyId"]; ok {
		var exists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT FROM specialty WHERE specialty_id = $1)", specialty).Scan(&exists); err != nil {
			return page, err
		}
		if !exists {
			return page, ErrNotFound
		}
	}
	var conditions []string
	var arguments []any
	for _, key := range []string{"recordNumber", "code", "specialtyId", "active", "search"} {
		value, exists := options.Filters[key]
		if !exists {
			continue
		}
		arguments = append(arguments, value)
		operator := " = "
		if key == "search" {
			operator = " ILIKE "
			escaped := strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(value.(string))
			arguments[len(arguments)-1] = "%" + escaped + "%"
		}
		conditions = append(conditions, fmt.Sprintf("%s%s$%d", r.column(r.Filters[key]), operator, len(arguments)))
	}
	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM "+r.Table+where, arguments...).Scan(&page.Total); err != nil {
		return page, err
	}
	sortField := strings.TrimPrefix(options.Sort, "-")
	order := r.column(sortField)
	if strings.HasPrefix(options.Sort, "-") {
		order += " DESC"
	}
	if sortField != "id" {
		order += ", " + r.ID
	}
	arguments = append(arguments, options.Limit, options.Offset)
	query := fmt.Sprintf("SELECT %s FROM %s%s ORDER BY %s LIMIT $%d OFFSET $%d", r.selection(), r.Table, where, order, len(arguments)-1, len(arguments))
	rows, err := tx.QueryContext(ctx, query, arguments...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		record, err := readRecord(rows)
		if err != nil {
			return page, err
		}
		page.Items = append(page.Items, record)
	}
	if err := rows.Err(); err != nil {
		return page, err
	}
	return page, tx.Commit()
}

func (s *PostgresStore) Create(ctx context.Context, name string, record Record) (int64, error) {
	r := resources[name]
	var columns, placeholders []string
	var values []any
	for _, field := range r.Fields {
		columns = append(columns, field.Column)
		values = append(values, record[field.Name])
		placeholders = append(placeholders, fmt.Sprintf("$%d", len(values)))
	}
	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) RETURNING %s", r.Table, strings.Join(columns, ", "), strings.Join(placeholders, ", "), r.ID)
	var id int64
	err := s.database.QueryRowContext(ctx, query, values...).Scan(&id)
	return id, databaseError(err, false)
}

func (s *PostgresStore) Update(ctx context.Context, name string, id int64, record Record) (Record, error) {
	r := resources[name]
	var assignments []string
	var values []any
	for _, field := range r.Fields {
		if value, exists := record[field.Name]; exists {
			values = append(values, value)
			assignments = append(assignments, fmt.Sprintf("%s = $%d", field.Column, len(values)))
		}
	}
	values = append(values, id)
	query := fmt.Sprintf("UPDATE %s SET %s WHERE %s = $%d RETURNING %s", r.Table, strings.Join(assignments, ", "), r.ID, len(values), r.selection())
	return readRecord(s.database.QueryRowContext(ctx, query, values...))
}

func (s *PostgresStore) Delete(ctx context.Context, name string, id int64) error {
	r := resources[name]
	result, err := s.database.ExecContext(ctx, "DELETE FROM "+r.Table+" WHERE "+r.ID+" = $1", id)
	if err != nil {
		return databaseError(err, true)
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		return ErrNotFound
	}
	return err
}
