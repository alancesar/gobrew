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
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	// Registers the "pgx" database/sql driver.
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/recipe/style"
	"gobrew/pkg/usecase"
)

const (
	// sgUnit and brixUnit are the gravity_unit values: a hydrometer reading
	// in SG, a refractometer reading in Brix.
	sgUnit   = "sg"
	brixUnit = "brix"
)

var (
	// gravityUnits maps a density unit symbol to its gravity_unit value.
	gravityUnits = map[string]string{
		density.SG.Symbol():   sgUnit,
		density.Brix.Symbol(): brixUnit,
	}

	// likeEscaper escapes the ILIKE wildcards with the default escape
	// character, the backslash.
	likeEscaper = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)
)

type (
	// textArray scans a PostgreSQL text[] column.
	textArray []string
)

// Scan reads a text[] value; NULL gives nil.
func (a *textArray) Scan(src any) error {
	return pgtype.NewMap().SQLScanner((*[]string)(a)).Scan(src)
}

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

// nullString returns NULL for an empty string.
func nullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

// nullPositive returns NULL for zero, the value the domain uses for "not
// given".
func nullPositive(v float64) sql.NullFloat64 {
	return sql.NullFloat64{Float64: v, Valid: v != 0}
}

// nullFloat returns a valid value, zero included.
func nullFloat(v float64) sql.NullFloat64 {
	return sql.NullFloat64{Float64: v, Valid: true}
}

// nullPositiveInt returns NULL for zero, the value the domain uses for "not
// given".
func nullPositiveInt(v int64) sql.NullInt64 {
	return sql.NullInt64{Int64: v, Valid: v != 0}
}

// nullDate returns NULL for the zero time, the value the domain uses for "not
// given".
func nullDate(t time.Time) sql.NullTime {
	return sql.NullTime{Time: t, Valid: !t.IsZero()}
}

// dateOf returns the day of a DATE column at midnight UTC, or the zero time
// for NULL.
func dateOf(t sql.NullTime) time.Time {
	if !t.Valid {
		return time.Time{}
	}

	return batch.Date(t.Time)
}

// rangeOf returns the range from minimum to maximum, or nil when either is
// NULL.
func rangeOf(minimum, maximum sql.NullFloat64) *style.Range[float64] {
	if !minimum.Valid || !maximum.Valid {
		return nil
	}

	return &style.Range[float64]{Min: minimum.Float64, Max: maximum.Float64}
}

// likePattern returns an ILIKE pattern that matches s anywhere, with the
// wildcards and the escape character in s taken literally.
func likePattern(s string) string {
	return "%" + likeEscaper.Replace(s) + "%"
}
