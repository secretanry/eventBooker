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

type BookingRepository struct {
	db *dbpg.DB
}

func NewBookingRepository(db *dbpg.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Create(ctx context.Context, booking *structs.Booking) error {
	booking.ID = uuid.New().String()
	booking.CreatedAt = time.Now().UTC()
	booking.UpdatedAt = time.Now().UTC()
	booking.Status = structs.BookingStatusPending

	metadataJSON, err := json.Marshal(booking.Metadata)
	if err != nil {
		metadataJSON = []byte("{}")
	}

	query := `
		INSERT INTO bookings (
			id, event_id, user_id, user_email, user_name, seats_count,
			status, created_at, updated_at, expires_at, metadata
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	_, err = r.db.Master.ExecContext(ctx, query,
		booking.ID, booking.EventID, booking.UserID, booking.UserEmail,
		booking.UserName, booking.SeatsCount, booking.Status,
		booking.CreatedAt, booking.UpdatedAt, booking.ExpiresAt,
		metadataJSON,
	)
	if err != nil {
		return fmt.Errorf("failed to create booking: %w", err)
	}

	return nil
}

func (r *BookingRepository) GetByID(ctx context.Context, id string) (*structs.Booking, error) {
	query := `
		SELECT id, event_id, user_id, user_email, user_name, seats_count,
		       status, created_at, updated_at, confirmed_at, cancelled_at,
		       expires_at, cancellation_reason, metadata
		FROM bookings
		WHERE id = $1
	`

	var booking structs.Booking
	var confirmedAt, cancelledAt sql.NullTime
	var cancellationReason sql.NullString
	var metadataJSON []byte
	row := r.db.Master.QueryRowContext(ctx, query, id)
	err := row.Scan(
		&booking.ID, &booking.EventID, &booking.UserID, &booking.UserEmail,
		&booking.UserName, &booking.SeatsCount, &booking.Status,
		&booking.CreatedAt, &booking.UpdatedAt, &confirmedAt, &cancelledAt,
		&booking.ExpiresAt, &cancellationReason, &metadataJSON,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("booking not found")
		}
		return nil, fmt.Errorf("failed to get booking: %w", err)
	}

	if confirmedAt.Valid {
		booking.ConfirmedAt = &confirmedAt.Time
	}
	if cancelledAt.Valid {
		booking.CancelledAt = &cancelledAt.Time
	}
	if cancellationReason.Valid {
		booking.CancellationReason = cancellationReason.String
	}

	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &booking.Metadata); err != nil {
			booking.Metadata = nil
		}
	}

	return &booking, nil
}

func (r *BookingRepository) Update(ctx context.Context, booking *structs.Booking) error {
	booking.UpdatedAt = time.Now().UTC()

	metadataJSON, err := json.Marshal(booking.Metadata)
	if err != nil {
		metadataJSON = []byte("{}")
	}

	query := `
		UPDATE bookings
		SET status = $1, confirmed_at = $2, cancelled_at = $3,
		    cancellation_reason = $4, updated_at = $5, metadata = $6
		WHERE id = $7
	`

	_, err = r.db.Master.ExecContext(ctx, query,
		booking.Status, booking.ConfirmedAt, booking.CancelledAt,
		booking.CancellationReason, booking.UpdatedAt, metadataJSON,
		booking.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update booking: %w", err)
	}

	return nil
}

func (r *BookingRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM bookings WHERE id = $1`

	_, err := r.db.Master.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete booking: %w", err)
	}

	return nil
}

func (r *BookingRepository) GetByEventID(ctx context.Context, eventID string, limit, offset int) ([]*structs.Booking, int, error) {

	var total int
	countQuery := `SELECT COUNT(*) FROM bookings WHERE event_id = $1`
	row := r.db.Master.QueryRowContext(ctx, countQuery, eventID)
	if err := row.Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count bookings: %w", err)
	}

	query := `
		SELECT id, event_id, user_id, user_email, user_name, seats_count,
		       status, created_at, updated_at, confirmed_at, cancelled_at,
		       expires_at, cancellation_reason, metadata
		FROM bookings
		WHERE event_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Master.QueryContext(ctx, query, eventID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list bookings: %w", err)
	}
	defer rows.Close()

	var bookings []*structs.Booking
	for rows.Next() {
		var booking structs.Booking
		var confirmedAt, cancelledAt sql.NullTime
		var cancellationReason sql.NullString
		var metadataJSON []byte
		if err := rows.Scan(
			&booking.ID, &booking.EventID, &booking.UserID, &booking.UserEmail,
			&booking.UserName, &booking.SeatsCount, &booking.Status,
			&booking.CreatedAt, &booking.UpdatedAt, &confirmedAt, &cancelledAt,
			&booking.ExpiresAt, &cancellationReason, &metadataJSON,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan booking: %w", err)
		}

		if confirmedAt.Valid {
			booking.ConfirmedAt = &confirmedAt.Time
		}
		if cancelledAt.Valid {
			booking.CancelledAt = &cancelledAt.Time
		}
		if cancellationReason.Valid {
			booking.CancellationReason = cancellationReason.String
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &booking.Metadata); err != nil {
				booking.Metadata = nil
			}
		}

		bookings = append(bookings, &booking)
	}

	return bookings, total, nil
}

func (r *BookingRepository) GetByUserID(ctx context.Context, userID string, limit, offset int) ([]*structs.Booking, int, error) {

	var total int
	countQuery := `SELECT COUNT(*) FROM bookings WHERE user_id = $1`
	row := r.db.Master.QueryRowContext(ctx, countQuery, userID)
	if err := row.Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count bookings: %w", err)
	}

	query := `
		SELECT id, event_id, user_id, user_email, user_name, seats_count,
		       status, created_at, updated_at, confirmed_at, cancelled_at,
		       expires_at, cancellation_reason, metadata
		FROM bookings
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Master.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list bookings: %w", err)
	}
	defer rows.Close()

	var bookings []*structs.Booking
	for rows.Next() {
		var booking structs.Booking
		var confirmedAt, cancelledAt sql.NullTime
		var cancellationReason sql.NullString
		var metadataJSON []byte
		if err := rows.Scan(
			&booking.ID, &booking.EventID, &booking.UserID, &booking.UserEmail,
			&booking.UserName, &booking.SeatsCount, &booking.Status,
			&booking.CreatedAt, &booking.UpdatedAt, &confirmedAt, &cancelledAt,
			&booking.ExpiresAt, &cancellationReason, &metadataJSON,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan booking: %w", err)
		}

		if confirmedAt.Valid {
			booking.ConfirmedAt = &confirmedAt.Time
		}
		if cancelledAt.Valid {
			booking.CancelledAt = &cancelledAt.Time
		}
		if cancellationReason.Valid {
			booking.CancellationReason = cancellationReason.String
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &booking.Metadata); err != nil {
				booking.Metadata = nil
			}
		}

		bookings = append(bookings, &booking)
	}

	return bookings, total, nil
}

func (r *BookingRepository) GetByUserEmail(ctx context.Context, email string) ([]*structs.Booking, error) {
	query := `
		SELECT id, event_id, user_id, user_email, user_name, seats_count,
		       status, created_at, updated_at, confirmed_at, cancelled_at,
		       expires_at, cancellation_reason, metadata
		FROM bookings
		WHERE user_email = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Master.QueryContext(ctx, query, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get bookings by email: %w", err)
	}
	defer rows.Close()

	var bookings []*structs.Booking
	for rows.Next() {
		var booking structs.Booking
		var confirmedAt, cancelledAt sql.NullTime
		var cancellationReason sql.NullString
		var metadataJSON []byte
		if err := rows.Scan(
			&booking.ID, &booking.EventID, &booking.UserID, &booking.UserEmail,
			&booking.UserName, &booking.SeatsCount, &booking.Status,
			&booking.CreatedAt, &booking.UpdatedAt, &confirmedAt, &cancelledAt,
			&booking.ExpiresAt, &cancellationReason, &metadataJSON,
		); err != nil {
			return nil, fmt.Errorf("failed to scan booking: %w", err)
		}

		if confirmedAt.Valid {
			booking.ConfirmedAt = &confirmedAt.Time
		}
		if cancelledAt.Valid {
			booking.CancelledAt = &cancelledAt.Time
		}
		if cancellationReason.Valid {
			booking.CancellationReason = cancellationReason.String
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &booking.Metadata); err != nil {
				booking.Metadata = nil
			}
		}

		bookings = append(bookings, &booking)
	}

	return bookings, nil
}

func (r *BookingRepository) GetExpiredBookings(ctx context.Context, limit int) ([]*structs.Booking, error) {
	query := `
		SELECT id, event_id, user_id, user_email, user_name, seats_count,
		       status, created_at, updated_at, confirmed_at, cancelled_at,
		       expires_at, cancellation_reason, metadata
		FROM bookings
		WHERE status = $1 AND expires_at < $2
		ORDER BY expires_at ASC
		LIMIT $3
	`

	rows, err := r.db.Master.QueryContext(ctx, query, structs.BookingStatusPending, time.Now().UTC(), limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get expired bookings: %w", err)
	}
	defer rows.Close()

	var bookings []*structs.Booking
	for rows.Next() {
		var booking structs.Booking
		var confirmedAt, cancelledAt sql.NullTime
		var cancellationReason sql.NullString
		var metadataJSON []byte
		if err := rows.Scan(
			&booking.ID, &booking.EventID, &booking.UserID, &booking.UserEmail,
			&booking.UserName, &booking.SeatsCount, &booking.Status,
			&booking.CreatedAt, &booking.UpdatedAt, &confirmedAt, &cancelledAt,
			&booking.ExpiresAt, &cancellationReason, &metadataJSON,
		); err != nil {
			return nil, fmt.Errorf("failed to scan booking: %w", err)
		}

		if confirmedAt.Valid {
			booking.ConfirmedAt = &confirmedAt.Time
		}
		if cancelledAt.Valid {
			booking.CancelledAt = &cancelledAt.Time
		}
		if cancellationReason.Valid {
			booking.CancellationReason = cancellationReason.String
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &booking.Metadata); err != nil {
				booking.Metadata = nil
			}
		}

		bookings = append(bookings, &booking)
	}

	return bookings, nil
}

func (r *BookingRepository) CancelBooking(ctx context.Context, bookingID, reason string) error {
	now := time.Now().UTC()
	query := `
		UPDATE bookings
		SET status = $1, cancelled_at = $2, cancellation_reason = $3, updated_at = $4
		WHERE id = $5 AND status = $6
	`

	result, err := r.db.Master.ExecContext(ctx, query,
		structs.BookingStatusCancelled, now, reason, now,
		bookingID, structs.BookingStatusPending,
	)
	if err != nil {
		return fmt.Errorf("failed to cancel booking: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("booking not found or already processed")
	}

	return nil
}

func (r *BookingRepository) ConfirmBooking(ctx context.Context, bookingID string) error {
	now := time.Now().UTC()
	query := `
		UPDATE bookings
		SET status = $1, confirmed_at = $2, updated_at = $3
		WHERE id = $4 AND status = $5
	`

	result, err := r.db.Master.ExecContext(ctx, query,
		structs.BookingStatusConfirmed, now, now,
		bookingID, structs.BookingStatusPending,
	)
	if err != nil {
		return fmt.Errorf("failed to confirm booking: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("booking not found or already processed")
	}

	return nil
}
