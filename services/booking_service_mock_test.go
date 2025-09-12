package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"base/mocks"
	"base/structs"
)


func TestBookingService_CreateBooking_WithMocks(t *testing.T) {

	mockBookingRepo := new(mocks.MockBookingRepository)
	mockEventRepo := new(mocks.MockEventRepository)
	mockUserService := new(mocks.MockUserService)
	mockNotif := new(mocks.MockNotificationService)


	service := NewBookingService(mockBookingRepo, mockEventRepo, mockUserService, mockNotif)

	ctx := context.Background()
	eventID := "event-123"
	userEmail := "test@example.com"
	userName := "Test User"


	mockEvent := &structs.Event{
		ID:                    eventID,
		Name:                  "Test Event",
		TotalSeats:            100,
		AvailableSeats:        50,
		BookingTimeoutMinutes: 15,
		RequiresConfirmation:  true,
		Status:                "active",
	}


	mockUser := &structs.User{
		ID:    "user-123",
		Email: userEmail,
		Name:  userName,
	}


	mockEventRepo.On("GetByID", ctx, eventID).Return(mockEvent, nil)
	mockUserService.On("GetOrCreateUserByEmail", ctx, userEmail, userName).Return(mockUser, nil)
	mockBookingRepo.On("Create", ctx, mock.AnythingOfType("*structs.Booking")).Run(func(args mock.Arguments) {

		booking := args.Get(1).(*structs.Booking)
		booking.ID = "generated-id-123"
		booking.Status = "pending"
	}).Return(nil)
	mockEventRepo.On("UpdateAvailableSeats", ctx, eventID, -2).Return(nil)

	mockNotif.On("SendBookingConfirmation", mock.Anything, mock.Anything, mockEvent).Return(nil)


	req := &structs.CreateBookingRequest{
		UserEmail:  userEmail,
		UserName:   userName,
		SeatsCount: 2,
	}
	booking, err := service.CreateBooking(ctx, eventID, req)


	assert.NoError(t, err)
	assert.NotNil(t, booking)
	assert.Equal(t, "generated-id-123", booking.ID)
	assert.Equal(t, eventID, booking.EventID)
	assert.Equal(t, mockUser.ID, booking.UserID)
	assert.Equal(t, 2, booking.SeatsCount)
	assert.Equal(t, "pending", booking.Status)


	mockEventRepo.AssertExpectations(t)
	mockUserService.AssertExpectations(t)
	mockBookingRepo.AssertExpectations(t)
}


func TestBookingService_CreateBooking_EventNotFound_WithMocks(t *testing.T) {
	mockBookingRepo := new(mocks.MockBookingRepository)
	mockEventRepo := new(mocks.MockEventRepository)
	mockUserService := new(mocks.MockUserService)
	mockNotif := new(mocks.MockNotificationService)

	service := NewBookingService(mockBookingRepo, mockEventRepo, mockUserService, mockNotif)

	ctx := context.Background()
	eventID := "nonexistent"


	mockEventRepo.On("GetByID", ctx, eventID).Return(nil, errors.New("event not found"))


	req := &structs.CreateBookingRequest{
		UserEmail:  "test@example.com",
		UserName:   "Test User",
		SeatsCount: 1,
	}
	booking, err := service.CreateBooking(ctx, eventID, req)


	assert.Error(t, err)
	assert.Nil(t, booking)
	assert.Contains(t, err.Error(), "event not found")

	mockEventRepo.AssertExpectations(t)
}


func TestBookingService_CreateBooking_InsufficientSeats_WithMocks(t *testing.T) {
	mockBookingRepo := new(mocks.MockBookingRepository)
	mockEventRepo := new(mocks.MockEventRepository)
	mockUserService := new(mocks.MockUserService)
	mockNotif := new(mocks.MockNotificationService)

	service := NewBookingService(mockBookingRepo, mockEventRepo, mockUserService, mockNotif)

	ctx := context.Background()
	eventID := "event-123"


	mockEvent := &structs.Event{
		ID:             eventID,
		AvailableSeats: 1,
		Status:         "active",
	}

	mockEventRepo.On("GetByID", ctx, eventID).Return(mockEvent, nil)


	req := &structs.CreateBookingRequest{
		UserEmail:  "test@example.com",
		UserName:   "Test User",
		SeatsCount: 5,
	}
	booking, err := service.CreateBooking(ctx, eventID, req)


	assert.Error(t, err)
	assert.Nil(t, booking)
	assert.Contains(t, err.Error(), "not enough seats")

	mockEventRepo.AssertExpectations(t)
}


func TestBookingService_ProcessExpiredBookings_WithMocks(t *testing.T) {
	mockBookingRepo := new(mocks.MockBookingRepository)
	mockEventRepo := new(mocks.MockEventRepository)
	mockUserService := new(mocks.MockUserService)
	mockNotif := new(mocks.MockNotificationService)

	service := NewBookingService(mockBookingRepo, mockEventRepo, mockUserService, mockNotif)

	ctx := context.Background()


	expiredBookings := []*structs.Booking{
		{
			ID:         "booking-1",
			EventID:    "event-1",
			Status:     "pending",
			SeatsCount: 2,
			ExpiresAt:  time.Now().Add(-1 * time.Hour),
		},
	}

	mockEvent := &structs.Event{ID: "event-1", Name: "Event 1"}


	mockBookingRepo.On("GetExpiredBookings", ctx, 100).Return(expiredBookings, nil)
	mockEventRepo.On("GetByID", ctx, "event-1").Return(mockEvent, nil)
	mockBookingRepo.On("CancelBooking", ctx, "booking-1", "expired").Return(nil)
	mockEventRepo.On("UpdateAvailableSeats", ctx, "event-1", 2).Return(nil)
	mockNotif.On("SendBookingExpiration", ctx, expiredBookings[0], mockEvent).Return(nil)


	count, err := service.ProcessExpiredBookings(ctx)


	assert.NoError(t, err)
	assert.Equal(t, 1, count)

	mockBookingRepo.AssertExpectations(t)
	mockEventRepo.AssertExpectations(t)
	mockNotif.AssertExpectations(t)
}
