package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// ErrConflict indicates a scheduling conflict (time overlap).
var ErrConflict = errors.New("scheduling conflict: time slot overlaps with an existing appointment")

// IsSerializationFailure returns true if the error is PostgreSQL 40001.
func IsSerializationFailure(err error) bool {
	var pgErr *pgconn.PgError
	return err != nil && errors.As(err, &pgErr) && pgErr.Code == "40001"
}
