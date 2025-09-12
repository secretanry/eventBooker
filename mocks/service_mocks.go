package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"base/structs"
)


type MockUserService struct {
	mock.Mock
}

func (m *MockUserService) CreateUser(ctx context.Context, req *structs.CreateUserRequest) (*structs.User, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*structs.User), args.Error(1)
}

func (m *MockUserService) GetUser(ctx context.Context, id string) (*structs.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*structs.User), args.Error(1)
}

func (m *MockUserService) GetUserByEmail(ctx context.Context, email string) (*structs.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*structs.User), args.Error(1)
}

func (m *MockUserService) UpdateUser(ctx context.Context, id string, req *structs.UpdateUserRequest) (*structs.User, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*structs.User), args.Error(1)
}

func (m *MockUserService) DeleteUser(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserService) GetOrCreateUserByEmail(ctx context.Context, email, name string) (*structs.User, error) {
	args := m.Called(ctx, email, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*structs.User), args.Error(1)
}


type MockEventService struct {
	mock.Mock
}

func (m *MockEventService) CreateEvent(ctx context.Context, req *structs.CreateEventRequest) (*structs.Event, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*structs.Event), args.Error(1)
}

func (m *MockEventService) GetEvent(ctx context.Context, id string) (*structs.Event, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*structs.Event), args.Error(1)
}

func (m *MockEventService) UpdateEvent(ctx context.Context, id string, req *structs.UpdateEventRequest) (*structs.Event, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*structs.Event), args.Error(1)
}

func (m *MockEventService) DeleteEvent(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockEventService) ListEvents(ctx context.Context, status string, page, perPage int) ([]*structs.Event, int, error) {
	args := m.Called(ctx, status, page, perPage)
	if args.Get(0) == nil {
		return nil, args.Int(1), args.Error(2)
	}
	return args.Get(0).([]*structs.Event), args.Int(1), args.Error(2)
}

func (m *MockEventService) GetUpcomingEvents(ctx context.Context, limit int) ([]*structs.Event, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*structs.Event), args.Error(1)
}


type MockBookingService struct {
	mock.Mock
}

func (m *MockBookingService) CreateBooking(ctx context.Context, eventID string, req *structs.CreateBookingRequest) (*structs.Booking, error) {
	args := m.Called(ctx, eventID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*structs.Booking), args.Error(1)
}

func (m *MockBookingService) GetBooking(ctx context.Context, id string) (*structs.Booking, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*structs.Booking), args.Error(1)
}

func (m *MockBookingService) ConfirmBooking(ctx context.Context, eventID, bookingID string) (*structs.Booking, error) {
	args := m.Called(ctx, eventID, bookingID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*structs.Booking), args.Error(1)
}

func (m *MockBookingService) CancelBooking(ctx context.Context, bookingID, reason string) error {
	args := m.Called(ctx, bookingID, reason)
	return args.Error(0)
}

func (m *MockBookingService) GetEventBookings(ctx context.Context, eventID string, page, perPage int) ([]*structs.Booking, int, error) {
	args := m.Called(ctx, eventID, page, perPage)
	if args.Get(0) == nil {
		return nil, args.Int(1), args.Error(2)
	}
	return args.Get(0).([]*structs.Booking), args.Int(1), args.Error(2)
}

func (m *MockBookingService) GetUserBookings(ctx context.Context, email string) ([]*structs.Booking, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*structs.Booking), args.Error(1)
}

func (m *MockBookingService) ProcessExpiredBookings(ctx context.Context) (int, error) {
	args := m.Called(ctx)
	return args.Int(0), args.Error(1)
}


type MockNotificationService struct {
	mock.Mock
}

func (m *MockNotificationService) SendBookingConfirmation(ctx context.Context, booking *structs.Booking, event *structs.Event) error {
	args := m.Called(ctx, booking, event)
	return args.Error(0)
}

func (m *MockNotificationService) SendBookingCancellation(ctx context.Context, booking *structs.Booking, event *structs.Event, reason string) error {
	args := m.Called(ctx, booking, event, reason)
	return args.Error(0)
}

func (m *MockNotificationService) SendBookingExpiration(ctx context.Context, booking *structs.Booking, event *structs.Event) error {
	args := m.Called(ctx, booking, event)
	return args.Error(0)
}
