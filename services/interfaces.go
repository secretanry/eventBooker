package services

import (
	"context"

	"base/structs"
)


type EventService interface {
	CreateEvent(ctx context.Context, req *structs.CreateEventRequest) (*structs.Event, error)
	GetEvent(ctx context.Context, id string) (*structs.Event, error)
	UpdateEvent(ctx context.Context, id string, req *structs.UpdateEventRequest) (*structs.Event, error)
	DeleteEvent(ctx context.Context, id string) error
	ListEvents(ctx context.Context, status string, page, perPage int) ([]*structs.Event, int, error)
	GetUpcomingEvents(ctx context.Context, limit int) ([]*structs.Event, error)
}


type BookingService interface {
	CreateBooking(ctx context.Context, eventID string, req *structs.CreateBookingRequest) (*structs.Booking, error)
	GetBooking(ctx context.Context, id string) (*structs.Booking, error)
	ConfirmBooking(ctx context.Context, eventID, bookingID string) (*structs.Booking, error)
	CancelBooking(ctx context.Context, bookingID, reason string) error
	GetEventBookings(ctx context.Context, eventID string, page, perPage int) ([]*structs.Booking, int, error)
	GetUserBookings(ctx context.Context, email string) ([]*structs.Booking, error)
	ProcessExpiredBookings(ctx context.Context) (int, error)
}


type UserService interface {
	CreateUser(ctx context.Context, req *structs.CreateUserRequest) (*structs.User, error)
	GetUser(ctx context.Context, id string) (*structs.User, error)
	GetUserByEmail(ctx context.Context, email string) (*structs.User, error)
	UpdateUser(ctx context.Context, id string, req *structs.UpdateUserRequest) (*structs.User, error)
	DeleteUser(ctx context.Context, id string) error
	GetOrCreateUserByEmail(ctx context.Context, email, name string) (*structs.User, error)
}


type NotificationService interface {
	SendBookingConfirmation(ctx context.Context, booking *structs.Booking, event *structs.Event) error
	SendBookingCancellation(ctx context.Context, booking *structs.Booking, event *structs.Event, reason string) error
	SendBookingExpiration(ctx context.Context, booking *structs.Booking, event *structs.Event) error
}
