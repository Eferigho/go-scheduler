package domain

import (
	"fmt"
	"time"
)

// Appointment represents a scheduled appointment in the domain.
type Appointment struct {
	ID          string
	Title       string
	Description string
	StartTime   time.Time
	EndTime     time.Time
	UserID      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Validate checks appointment fields for validity.
func (a *Appointment) Validate() error {
	if a.Title == "" {
		return fmt.Errorf("title is required")
	}
	if a.StartTime.IsZero() {
		return fmt.Errorf("start_time is required")
	}
	if a.EndTime.IsZero() {
		return fmt.Errorf("end_time is required")
	}
	if !a.EndTime.After(a.StartTime) {
		return fmt.Errorf("end_time must be after start_time")
	}
	if a.UserID == "" {
		return fmt.Errorf("user_id is required")
	}
	return nil
}
