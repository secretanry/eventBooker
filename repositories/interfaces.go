package repositories

import (
	"context"

	"base/structs"
)


type UserRepositoryInterface interface {
	Create(ctx context.Context, user *structs.User) error
	GetByID(ctx context.Context, id string) (*structs.User, error)
	GetByEmail(ctx context.Context, email string) (*structs.User, error)
	Update(ctx context.Context, user *structs.User) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, limit, offset int) ([]*structs.User, int, error)
}


type EventRepositoryInterface interface {
	Create(ctx context.Context, event *structs.Event) error
	GetByID(ctx context.Context, id string) (*structs.Event, error)
	Update(ctx context.Context, event *structs.Event) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, status string, limit, offset int) ([]*structs.Event, int, error)
	GetUpcomingEvents(ctx context.Context, limit int) ([]*structs.Event, error)
	UpdateAvailableSeats(ctx context.Context, eventID string, delta int) error
}


type BookingRepositoryInterface interface {
	Create(ctx context.Context, booking *structs.Booking) error
	GetByID(ctx context.Context, id string) (*structs.Booking, error)
	Update(ctx context.Context, booking *structs.Booking) error
	Delete(ctx context.Context, id string) error
	GetByEventID(ctx context.Context, eventID string, page, perPage int) ([]*structs.Booking, int, error)
	GetByUserEmail(ctx context.Context, email string) ([]*structs.Booking, error)
	GetExpiredBookings(ctx context.Context, limit int) ([]*structs.Booking, error)
	CancelBooking(ctx context.Context, bookingID string, reason string) error
	ConfirmBooking(ctx context.Context, bookingID string) error
}
