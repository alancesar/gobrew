// Package postgres stores recipes, equipment profiles, batches and their
// logbooks in PostgreSQL, with the schema in seed/equipment_schema.sql,
// seed/recipe_schema.sql, seed/batch_schema.sql and seed/logbook_schema.sql,
// and reads the catalogs of seed/style_schema.sql, seed/hop_schema.sql,
// seed/fermentable_schema.sql and seed/yeast_schema.sql.
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	// Registers the "pgx" database/sql driver.
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"

	"gobrew/pkg/usecase"
)

var (
	// likeEscaper escapes the ILIKE wildcards with the default escape
	// character, the backslash.
	likeEscaper = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)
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

// isForeignKeyViolation reports whether err is a foreign key violation
// (SQLSTATE 23503): a row refers to a missing one, or a deleted row is still
// referred to.
func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) && pgErr.Code == "23503"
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

// likePattern returns an ILIKE pattern that matches s anywhere, with the
// wildcards and the escape character in s taken literally.
func likePattern(s string) string {
	return "%" + likeEscaper.Replace(s) + "%"
}
