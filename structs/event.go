package structs

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)


type Event struct {
	ID                    string        `json:"id" db:"id"`
	Name                  string        `json:"name" db:"name"`
	Description           string        `json:"description,omitempty" db:"description"`
	EventDate             time.Time     `json:"event_date" db:"event_date"`
	TotalSeats            int           `json:"total_seats" db:"total_seats"`
	AvailableSeats        int           `json:"available_seats" db:"available_seats"`
	BookingTimeoutMinutes int           `json:"booking_timeout_minutes" db:"booking_timeout_minutes"`
	RequiresConfirmation  bool          `json:"requires_confirmation" db:"requires_confirmation"`
	Status                string        `json:"status" db:"status"`
	CreatedAt             time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt             time.Time     `json:"updated_at" db:"updated_at"`
	Metadata              EventMetadata `json:"metadata,omitempty" db:"metadata"`
}


type EventMetadata map[string]interface{}


func (m EventMetadata) Value() (driver.Value, error) {
	if m == nil {
		return nil, nil
	}
	return json.Marshal(m)
}


func (m *EventMetadata) Scan(value interface{}) error {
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


type CreateEventRequest struct {
	Name                  string        `json:"name" binding:"required"`
	Description           string        `json:"description,omitempty"`
	EventDate             time.Time     `json:"event_date" binding:"required"`
	TotalSeats            int           `json:"total_seats" binding:"required,gt=0"`
	BookingTimeoutMinutes int           `json:"booking_timeout_minutes,omitempty"`
	RequiresConfirmation  bool          `json:"requires_confirmation"`
	Metadata              EventMetadata `json:"metadata,omitempty"`
}


type UpdateEventRequest struct {
	Name                  string        `json:"name,omitempty"`
	Description           string        `json:"description,omitempty"`
	EventDate             time.Time     `json:"event_date,omitempty"`
	TotalSeats            int           `json:"total_seats,omitempty"`
	BookingTimeoutMinutes int           `json:"booking_timeout_minutes,omitempty"`
	RequiresConfirmation  *bool         `json:"requires_confirmation,omitempty"`
	Status                string        `json:"status,omitempty"`
	Metadata              EventMetadata `json:"metadata,omitempty"`
}


type EventResponse struct {
	ID                    string        `json:"id"`
	Name                  string        `json:"name"`
	Description           string        `json:"description,omitempty"`
	EventDate             time.Time     `json:"event_date"`
	TotalSeats            int           `json:"total_seats"`
	AvailableSeats        int           `json:"available_seats"`
	BookedSeats           int           `json:"booked_seats"`
	BookingTimeoutMinutes int           `json:"booking_timeout_minutes"`
	RequiresConfirmation  bool          `json:"requires_confirmation"`
	Status                string        `json:"status"`
	CreatedAt             time.Time     `json:"created_at"`
	UpdatedAt             time.Time     `json:"updated_at"`
	Metadata              EventMetadata `json:"metadata,omitempty"`
}


func (e *Event) ToResponse() *EventResponse {
	return &EventResponse{
		ID:                    e.ID,
		Name:                  e.Name,
		Description:           e.Description,
		EventDate:             e.EventDate,
		TotalSeats:            e.TotalSeats,
		AvailableSeats:        e.AvailableSeats,
		BookedSeats:           e.TotalSeats - e.AvailableSeats,
		BookingTimeoutMinutes: e.BookingTimeoutMinutes,
		RequiresConfirmation:  e.RequiresConfirmation,
		Status:                e.Status,
		CreatedAt:             e.CreatedAt,
		UpdatedAt:             e.UpdatedAt,
		Metadata:              e.Metadata,
	}
}


type EventListResponse struct {
	Events     []*EventResponse `json:"events"`
	Total      int              `json:"total"`
	Page       int              `json:"page"`
	PerPage    int              `json:"per_page"`
	TotalPages int              `json:"total_pages"`
}


const (
	EventStatusActive    = "active"
	EventStatusCancelled = "cancelled"
	EventStatusCompleted = "completed"
)
