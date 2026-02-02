package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Eferigho/go-scheduler/internal/repository"
	"github.com/Eferigho/go-scheduler/internal/service"
)

// Create inserts a new appointment. Uses a serializable transaction to check for overlaps first.
func (db *DB) Create(ctx context.Context, apt *service.Appointment) error {
	id := apt.ID
	if id == "" {
		id = uuid.New().String()
		apt.ID = id
	}

	tx, err := db.Pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// See if this time slot is already taken
	var exists bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM appointments
			WHERE start_time < to_timestamp($2) AND end_time > to_timestamp($1)
		)
	`, apt.StartTime, apt.EndTime).Scan(&exists)
	if err != nil {
		return fmt.Errorf("check overlap: %w", err)
	}
	if exists {
		return repository.ErrConflict
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO appointments (id, title, description, start_time, end_time, user_id, created_at, updated_at)
		VALUES ($1, $2, $3, to_timestamp($4), to_timestamp($5), $6, to_timestamp($7), to_timestamp($8))
	`,
		id, apt.Title, apt.Description,
		apt.StartTime, apt.EndTime,
		apt.UserID,
		apt.CreatedAt, apt.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert appointment: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}


// GetByID fetches one appointment by ID.
func (db *DB) GetByID(ctx context.Context, id string) (*service.Appointment, error) {
	var apt service.Appointment
	var startTime, endTime, createdAt, updatedAt int64
	err := db.Pool.QueryRow(ctx, `
		SELECT id, title, description,
			EXTRACT(EPOCH FROM start_time)::bigint,
			EXTRACT(EPOCH FROM end_time)::bigint,
			user_id,
			EXTRACT(EPOCH FROM created_at)::bigint,
			EXTRACT(EPOCH FROM updated_at)::bigint
		FROM appointments WHERE id = $1
	`, id).Scan(
		&apt.ID, &apt.Title, &apt.Description,
		&startTime, &endTime,
		&apt.UserID,
		&createdAt, &updatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get appointment: %w", err)
	}
	apt.StartTime = startTime
	apt.EndTime = endTime
	apt.CreatedAt = createdAt
	apt.UpdatedAt = updatedAt
	return &apt, nil
}

// List returns appointments, optionally filtered by user and time range.
func (db *DB) List(ctx context.Context, userID string, fromTime, toTime int64) ([]*service.Appointment, error) {
	query := `
		SELECT id, title, description,
			EXTRACT(EPOCH FROM start_time)::bigint,
			EXTRACT(EPOCH FROM end_time)::bigint,
			user_id,
			EXTRACT(EPOCH FROM created_at)::bigint,
			EXTRACT(EPOCH FROM updated_at)::bigint
		FROM appointments WHERE 1=1
	`
	args := []interface{}{}
	argNum := 1
	if userID != "" {
		query += fmt.Sprintf(" AND user_id = $%d", argNum)
		args = append(args, userID)
		argNum++
	}
	if fromTime > 0 {
		query += fmt.Sprintf(" AND end_time >= to_timestamp($%d)", argNum)
		args = append(args, fromTime)
		argNum++
	}
	if toTime > 0 {
		query += fmt.Sprintf(" AND start_time <= to_timestamp($%d)", argNum)
		args = append(args, toTime)
	}
	query += " ORDER BY start_time ASC"

	rows, err := db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list appointments: %w", err)
	}
	defer rows.Close()

	var appointments []*service.Appointment
	for rows.Next() {
		var apt service.Appointment
		var startTime, endTime, createdAt, updatedAt int64
		if err := rows.Scan(
			&apt.ID, &apt.Title, &apt.Description,
			&startTime, &endTime,
			&apt.UserID,
			&createdAt, &updatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan appointment: %w", err)
		}
		apt.StartTime = startTime
		apt.EndTime = endTime
		apt.CreatedAt = createdAt
		apt.UpdatedAt = updatedAt
		aptCopy := apt
		appointments = append(appointments, &aptCopy)
	}
	return appointments, rows.Err()
}

// Delete removes an appointment. No-op if it doesn't exist.
func (db *DB) Delete(ctx context.Context, id string) error {
	cmdTag, err := db.Pool.Exec(ctx, "DELETE FROM appointments WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete appointment: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return nil // idempotent
	}
	return nil
}

// HasOverlap checks if any appointment overlaps the given time range.
// Pass excludeID to ignore a specific appointment (e.g. when updating).
func (db *DB) HasOverlap(ctx context.Context, startTime, endTime int64, excludeID string) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1 FROM appointments
			WHERE start_time < to_timestamp($2) AND end_time > to_timestamp($1)
		)
	`
	args := []interface{}{startTime, endTime}
	if excludeID != "" {
		query = `
			SELECT EXISTS(
				SELECT 1 FROM appointments
				WHERE start_time < to_timestamp($2) AND end_time > to_timestamp($1) AND id != $3
			)
		`
		args = append(args, excludeID)
	}

	var exists bool
	err := db.Pool.QueryRow(ctx, query, args...).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check overlap: %w", err)
	}
	return exists, nil
}
