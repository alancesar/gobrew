package entity

import (
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"gobrew/pkg/batch"
	"gobrew/pkg/recipe/style"
)

type (
	// textArray scans a PostgreSQL text[] column.
	textArray []string
)

// Scan reads a text[] value; NULL gives nil.
func (a *textArray) Scan(src any) error {
	return pgtype.NewMap().SQLScanner((*[]string)(a)).Scan(src)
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

// nullFloatPtr returns NULL for nil, or a valid value, zero included.
func nullFloatPtr(v *float64) sql.NullFloat64 {
	if v == nil {
		return sql.NullFloat64{}
	}

	return nullFloat(*v)
}

// floatPtr returns a pointer to the float value, or nil for NULL.
func floatPtr(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}

	f := v.Float64

	return &f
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
