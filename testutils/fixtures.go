package testutils

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"

	"base/structs"
)

// CreateTestUser creates a test user
func CreateTestUser(email, name string) *structs.User {
	return &structs.User{
		ID:        uuid.New().String(),
		Email:     email,
		Name:      name,
		Phone:     "+1234567890",
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
}

// CreateTestEvent creates a test event
func CreateTestEvent(name string, totalSeats int) *structs.Event {
	return &structs.Event{
		ID:                    uuid.New().String(),
		Name:                  name,
		Description:           "Test event description",
		EventDate:             time.Now().UTC().Add(24 * time.Hour),
		TotalSeats:            totalSeats,
		AvailableSeats:        totalSeats,
		BookingTimeoutMinutes: 15,
		RequiresConfirmation:  true,
		Status:                structs.EventStatusActive,
		CreatedAt:             time.Now().UTC(),
		UpdatedAt:             time.Now().UTC(),
	}
}

// CreateTestBooking creates a test booking
func CreateTestBooking(eventID, userID, email, name string, seatsCount int) *structs.Booking {
	now := time.Now().UTC()
	return &structs.Booking{
		ID:         uuid.New().String(),
		EventID:    eventID,
		UserID:     userID,
		UserEmail:  email,
		UserName:   name,
		SeatsCount: seatsCount,
		Status:     structs.BookingStatusPending,
		CreatedAt:  now,
		UpdatedAt:  now,
		ExpiresAt:  now.Add(15 * time.Minute),
	}
}

// CreateExpiredBooking creates a booking that has already expired
func CreateExpiredBooking(eventID, userID, email, name string, seatsCount int) *structs.Booking {
	now := time.Now().UTC()
	return &structs.Booking{
		ID:         uuid.New().String(),
		EventID:    eventID,
		UserID:     userID,
		UserEmail:  email,
		UserName:   name,
		SeatsCount: seatsCount,
		Status:     structs.BookingStatusPending,
		CreatedAt:  now.Add(-30 * time.Minute),
		UpdatedAt:  now.Add(-30 * time.Minute),
		ExpiresAt:  now.Add(-10 * time.Minute),
	}
}

// AssertNoError fails the test if error is not nil
func AssertNoError(t TestingT, err error, msgAndArgs ...interface{}) {
	if err != nil {
		t.Helper()
		t.Fatalf("Unexpected error: %v %v", err, msgAndArgs)
	}
}

// AssertError fails the test if error is nil
func AssertError(t TestingT, err error, msgAndArgs ...interface{}) {
	if err == nil {
		t.Helper()
		t.Fatalf("Expected error but got nil %v", msgAndArgs)
	}
}

// AssertEqual fails the test if values are not equal
func AssertEqual(t TestingT, expected, actual interface{}, msgAndArgs ...interface{}) {
	if expected != actual {
		t.Helper()
		t.Fatalf("Not equal: expected=%v, actual=%v %v", expected, actual, msgAndArgs)
	}
}

// AssertNotNil fails the test if value is nil
func AssertNotNil(t TestingT, value interface{}, msgAndArgs ...interface{}) {
	if value == nil {
		t.Helper()
		t.Fatalf("Expected non-nil value %v", msgAndArgs)
	}
}

// TestingT is a minimal interface for testing
type TestingT interface {
	Helper()
	Fatalf(format string, args ...interface{})
}

// MockNotificationService is a mock notification service for testing
type MockNotificationService struct {
	ConfirmationsSent int
	CancellationsSent int
	ExpirationsSent   int
	mu                sync.Mutex
}

func NewMockNotificationService() *MockNotificationService {
	return &MockNotificationService{}
}

func (m *MockNotificationService) SendBookingConfirmation(ctx context.Context, booking *structs.Booking, event *structs.Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ConfirmationsSent++
	return nil
}

func (m *MockNotificationService) SendBookingCancellation(ctx context.Context, booking *structs.Booking, event *structs.Event, reason string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.CancellationsSent++
	return nil
}

func (m *MockNotificationService) SendBookingExpiration(ctx context.Context, booking *structs.Booking, event *structs.Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ExpirationsSent++
	return nil
}
