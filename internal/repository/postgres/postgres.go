// Package postgres stores recipes and equipment profiles in PostgreSQL, with
// the schema in seed/equipment_schema.sql and seed/recipe_schema.sql.
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	// Registers the "pgx" database/sql driver.
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"

	"gobrew/pkg/usecase"
)

// Open connects to the database at url
// ("postgres://user:password@host:5432/db?sslmode=disable") and checks the
// connection.
func Open(ctx context.Context, url string) (*sqlx.DB, error) {
	db, err := sqlx.ConnectContext(ctx, "pgx", url)
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	return db, nil
}

// notFound turns [sql.ErrNoRows] into [usecase.ErrNotFound].
func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return usecase.ErrNotFound
	}

	return err
}

// affected returns [usecase.ErrNotFound] when the statement changed no row.
func affected(result sql.Result) error {
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if n == 0 {
		return usecase.ErrNotFound
	}

	return nil
}

// nullString returns NULL for an empty string.
func nullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

// nullPositive returns NULL for zero, the value the domain uses for "not
// given".
func nullPositive(v float64) sql.NullFloat64 {
	return sql.NullFloat64{Float64: v, Valid: v != 0}
}
