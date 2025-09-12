package structs

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)


type Booking struct {
	ID                 string          `json:"id" db:"id"`
	EventID            string          `json:"event_id" db:"event_id"`
	UserID             string          `json:"user_id" db:"user_id"`
	UserEmail          string          `json:"user_email" db:"user_email"`
	UserName           string          `json:"user_name" db:"user_name"`
	SeatsCount         int             `json:"seats_count" db:"seats_count"`
	Status             string          `json:"status" db:"status"`
	CreatedAt          time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at" db:"updated_at"`
	ConfirmedAt        *time.Time      `json:"confirmed_at,omitempty" db:"confirmed_at"`
	CancelledAt        *time.Time      `json:"cancelled_at,omitempty" db:"cancelled_at"`
	ExpiresAt          time.Time       `json:"expires_at" db:"expires_at"`
	CancellationReason string          `json:"cancellation_reason,omitempty" db:"cancellation_reason"`
	Metadata           BookingMetadata `json:"metadata,omitempty" db:"metadata"`
}


type BookingMetadata map[string]interface{}


func (m BookingMetadata) Value() (driver.Value, error) {
	if m == nil {
		return nil, nil
	}
	return json.Marshal(m)
}


func (m *BookingMetadata) Scan(value interface{}) error {
	if value == nil {
		*m = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, m)
}


type CreateBookingRequest struct {
	UserEmail  string `json:"user_email" binding:"required,email"`
	UserName   string `json:"user_name" binding:"required"`
	SeatsCount int    `json:"seats_count" binding:"required,gt=0"`
}


type ConfirmBookingRequest struct {
	BookingID string `json:"booking_id" binding:"required"`
}


type CancelBookingRequest struct {
	Reason string `json:"reason,omitempty"`
}


type BookingResponse struct {
	ID                 string          `json:"id"`
	EventID            string          `json:"event_id"`
	UserEmail          string          `json:"user_email"`
	UserName           string          `json:"user_name"`
	SeatsCount         int             `json:"seats_count"`
	Status             string          `json:"status"`
	CreatedAt          time.Time       `json:"created_at"`
	ConfirmedAt        *time.Time      `json:"confirmed_at,omitempty"`
	CancelledAt        *time.Time      `json:"cancelled_at,omitempty"`
	ExpiresAt          time.Time       `json:"expires_at"`
	CancellationReason string          `json:"cancellation_reason,omitempty"`
	Metadata           BookingMetadata `json:"metadata,omitempty"`
}


type BookingWithEventResponse struct {
	*BookingResponse
	Event *EventResponse `json:"event"`
}


func (b *Booking) ToResponse() *BookingResponse {
	return &BookingResponse{
		ID:                 b.ID,
		EventID:            b.EventID,
		UserEmail:          b.UserEmail,
		UserName:           b.UserName,
		SeatsCount:         b.SeatsCount,
		Status:             b.Status,
		CreatedAt:          b.CreatedAt,
		ConfirmedAt:        b.ConfirmedAt,
		CancelledAt:        b.CancelledAt,
		ExpiresAt:          b.ExpiresAt,
		CancellationReason: b.CancellationReason,
		Metadata:           b.Metadata,
	}
}


type BookingListResponse struct {
	Bookings   []*BookingResponse `json:"bookings"`
	Total      int                `json:"total"`
	Page       int                `json:"page"`
	PerPage    int                `json:"per_page"`
	TotalPages int                `json:"total_pages"`
}


const (
	BookingStatusPending   = "pending"
	BookingStatusConfirmed = "confirmed"
	BookingStatusCancelled = "cancelled"
	BookingStatusExpired   = "expired"
)


const (
	CancellationReasonExpired        = "expired"
	CancellationReasonUserCancelled  = "user_cancelled"
	CancellationReasonEventCancelled = "event_cancelled"
	CancellationReasonAdminCancelled = "admin_cancelled"
)
