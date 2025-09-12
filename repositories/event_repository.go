package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/wb-go/wbf/dbpg"

	"base/structs"
)


type EventRepository struct {
	db *dbpg.DB
}


func NewEventRepository(db *dbpg.DB) *EventRepository {
	return &EventRepository{db: db}
}


func (r *EventRepository) Create(ctx context.Context, event *structs.Event) error {
	event.ID = uuid.New().String()
	event.CreatedAt = time.Now().UTC()
	event.UpdatedAt = time.Now().UTC()
	event.AvailableSeats = event.TotalSeats


	if event.Status == "" {
		event.Status = structs.EventStatusActive
	}

	metadataJSON, err := json.Marshal(event.Metadata)
	if err != nil {
		metadataJSON = []byte("{}")
	}

	query := `
		INSERT INTO events (
			id, name, description, event_date, total_seats, available_seats,
			booking_timeout_minutes, requires_confirmation, status,
			created_at, updated_at, metadata
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`

	_, err = r.db.Master.ExecContext(ctx, query,
		event.ID, event.Name, event.Description, event.EventDate,
		event.TotalSeats, event.AvailableSeats, event.BookingTimeoutMinutes,
		event.RequiresConfirmation, event.Status, event.CreatedAt,
		event.UpdatedAt, metadataJSON,
	)
	if err != nil {
		return fmt.Errorf("failed to create event: %w", err)
	}

	return nil
}


func (r *EventRepository) GetByID(ctx context.Context, id string) (*structs.Event, error) {
	query := `
		SELECT id, name, description, event_date, total_seats, available_seats,
		       booking_timeout_minutes, requires_confirmation, status,
		       created_at, updated_at, metadata
		FROM events
		WHERE id = $1
	`

	var event structs.Event
	var metadataJSON []byte
	row := r.db.Master.QueryRowContext(ctx, query, id)
	err := row.Scan(
		&event.ID, &event.Name, &event.Description, &event.EventDate,
		&event.TotalSeats, &event.AvailableSeats, &event.BookingTimeoutMinutes,
		&event.RequiresConfirmation, &event.Status, &event.CreatedAt,
		&event.UpdatedAt, &metadataJSON,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("event not found")
		}
		return nil, fmt.Errorf("failed to get event: %w", err)
	}

	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &event.Metadata); err != nil {
			event.Metadata = nil
		}
	}

	return &event, nil
}


func (r *EventRepository) Update(ctx context.Context, event *structs.Event) error {
	event.UpdatedAt = time.Now().UTC()

	metadataJSON, err := json.Marshal(event.Metadata)
	if err != nil {
		metadataJSON = []byte("{}")
	}

	query := `
		UPDATE events
		SET name = $1, description = $2, event_date = $3, total_seats = $4,
		    available_seats = $5, booking_timeout_minutes = $6,
		    requires_confirmation = $7, status = $8, updated_at = $9, metadata = $10
		WHERE id = $11
	`

	_, err = r.db.Master.ExecContext(ctx, query,
		event.Name, event.Description, event.EventDate, event.TotalSeats,
		event.AvailableSeats, event.BookingTimeoutMinutes,
		event.RequiresConfirmation, event.Status, event.UpdatedAt,
		metadataJSON, event.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update event: %w", err)
	}

	return nil
}


func (r *EventRepository) UpdateAvailableSeats(ctx context.Context, eventID string, delta int) error {
	query := `
		UPDATE events
		SET available_seats = available_seats + $1, updated_at = $2
		WHERE id = $3 AND available_seats + $1 >= 0 AND available_seats + $1 <= total_seats
	`

	result, err := r.db.Master.ExecContext(ctx, query, delta, time.Now().UTC(), eventID)
	if err != nil {
		return fmt.Errorf("failed to update available seats: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("failed to update seats: insufficient seats or invalid event")
	}

	return nil
}


func (r *EventRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM events WHERE id = $1`

	_, err := r.db.Master.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete event: %w", err)
	}

	return nil
}


func (r *EventRepository) List(ctx context.Context, status string, limit, offset int) ([]*structs.Event, int, error) {

	countQuery := `SELECT COUNT(*) FROM events WHERE 1=1`
	args := []interface{}{}

	if status != "" {
		countQuery += ` AND status = $1`
		args = append(args, status)
	}


	var total int
	row := r.db.Master.QueryRowContext(ctx, countQuery, args...)
	if err := row.Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count events: %w", err)
	}


	listQuery := `
		SELECT id, name, description, event_date, total_seats, available_seats,
		       booking_timeout_minutes, requires_confirmation, status,
		       created_at, updated_at, metadata
		FROM events
		WHERE 1=1
	`

	listArgs := []interface{}{}
	argIndex := 1

	if status != "" {
		listQuery += fmt.Sprintf(` AND status = $%d`, argIndex)
		listArgs = append(listArgs, status)
		argIndex++
	}

	listQuery += fmt.Sprintf(` ORDER BY event_date ASC LIMIT $%d OFFSET $%d`, argIndex, argIndex+1)
	listArgs = append(listArgs, limit, offset)


	rows, err := r.db.Master.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list events: %w", err)
	}
	defer rows.Close()

	var events []*structs.Event
	for rows.Next() {
		var event structs.Event
		var metadataJSON []byte
		if err := rows.Scan(
			&event.ID, &event.Name, &event.Description, &event.EventDate,
			&event.TotalSeats, &event.AvailableSeats, &event.BookingTimeoutMinutes,
			&event.RequiresConfirmation, &event.Status, &event.CreatedAt,
			&event.UpdatedAt, &metadataJSON,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan event: %w", err)
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &event.Metadata); err != nil {
				event.Metadata = nil
			}
		}

		events = append(events, &event)
	}

	return events, total, nil
}


func (r *EventRepository) GetUpcomingEvents(ctx context.Context, limit int) ([]*structs.Event, error) {
	query := `
		SELECT id, name, description, event_date, total_seats, available_seats,
		       booking_timeout_minutes, requires_confirmation, status,
		       created_at, updated_at, metadata
		FROM events
		WHERE event_date > $1 AND status = $2
		ORDER BY event_date ASC
		LIMIT $3
	`

	rows, err := r.db.Master.QueryContext(ctx, query, time.Now().UTC(), structs.EventStatusActive, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get upcoming events: %w", err)
	}
	defer rows.Close()

	var events []*structs.Event
	for rows.Next() {
		var event structs.Event
		var metadataJSON []byte
		if err := rows.Scan(
			&event.ID, &event.Name, &event.Description, &event.EventDate,
			&event.TotalSeats, &event.AvailableSeats, &event.BookingTimeoutMinutes,
			&event.RequiresConfirmation, &event.Status, &event.CreatedAt,
			&event.UpdatedAt, &metadataJSON,
		); err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &event.Metadata); err != nil {
				event.Metadata = nil
			}
		}

		events = append(events, &event)
	}

	return events, nil
}
