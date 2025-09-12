package services

import (
	"context"
	"testing"
	"time"

	"base/repositories"
	"base/structs"
	"base/testutils"
)

func setupBookingServiceTest(t *testing.T) (*testutils.TestDB, BookingService, UserService, EventService, *structs.User, *structs.Event) {
	testDB := testutils.SetupTestDB(t)

	userRepo := repositories.NewUserRepository(testDB.DB)
	eventRepo := repositories.NewEventRepository(testDB.DB)
	bookingRepo := repositories.NewBookingRepository(testDB.DB)

	cfg := testutils.CreateTestConfig()

	mockNotif := testutils.NewMockNotificationService()
	userService := NewUserService(userRepo)
	eventService := NewEventService(eventRepo, cfg)
	bookingService := NewBookingService(bookingRepo, eventRepo, userService, mockNotif)

	ctx := context.Background()


	user, err := userService.CreateUser(ctx, &structs.CreateUserRequest{
		Email: "test@example.com",
		Name:  "Test User",
	})
	testutils.AssertNoError(t, err)


	event, err := eventService.CreateEvent(ctx, &structs.CreateEventRequest{
		Name:                  "Test Event",
		EventDate:             time.Now().UTC().Add(24 * time.Hour),
		TotalSeats:            100,
		BookingTimeoutMinutes: 15,
		RequiresConfirmation:  true,
	})
	testutils.AssertNoError(t, err)

	return testDB, bookingService, userService, eventService, user, event
}

func TestBookingService_CreateBooking(t *testing.T) {
	testDB, bookingService, _, _, user, event := setupBookingServiceTest(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()

	req := &structs.CreateBookingRequest{
		UserEmail:  user.Email,
		UserName:   user.Name,
		SeatsCount: 2,
	}

	booking, err := bookingService.CreateBooking(ctx, event.ID, req)
	testutils.AssertNoError(t, err)
	testutils.AssertNotNil(t, booking)
	testutils.AssertEqual(t, event.ID, booking.EventID)
	testutils.AssertEqual(t, user.Email, booking.UserEmail)
	testutils.AssertEqual(t, 2, booking.SeatsCount)
	testutils.AssertEqual(t, structs.BookingStatusPending, booking.Status)


	updatedEvent, err := testDB.DB.Master.QueryContext(ctx, "SELECT available_seats FROM events WHERE id = $1", event.ID)
	testutils.AssertNoError(t, err)
	defer updatedEvent.Close()

	var availableSeats int
	if updatedEvent.Next() {
		err = updatedEvent.Scan(&availableSeats)
		testutils.AssertNoError(t, err)
		testutils.AssertEqual(t, 98, availableSeats)
	}
}

func TestBookingService_CreateBooking_InsufficientSeats(t *testing.T) {
	testDB, bookingService, _, _, user, event := setupBookingServiceTest(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()

	req := &structs.CreateBookingRequest{
		UserEmail:  user.Email,
		UserName:   user.Name,
		SeatsCount: 150,
	}

	_, err := bookingService.CreateBooking(ctx, event.ID, req)
	testutils.AssertError(t, err)
}

func TestBookingService_CreateBooking_AutoCreateUser(t *testing.T) {
	testDB, bookingService, _, _, _, event := setupBookingServiceTest(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()

	req := &structs.CreateBookingRequest{
		UserEmail:  "newuser@example.com",
		UserName:   "New User",
		SeatsCount: 1,
	}

	booking, err := bookingService.CreateBooking(ctx, event.ID, req)
	testutils.AssertNoError(t, err)
	testutils.AssertNotNil(t, booking)
	testutils.AssertEqual(t, "newuser@example.com", booking.UserEmail)
}

func TestBookingService_ConfirmBooking(t *testing.T) {
	testDB, bookingService, _, _, user, event := setupBookingServiceTest(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()


	req := &structs.CreateBookingRequest{
		UserEmail:  user.Email,
		UserName:   user.Name,
		SeatsCount: 2,
	}
	booking, err := bookingService.CreateBooking(ctx, event.ID, req)
	testutils.AssertNoError(t, err)


	confirmed, err := bookingService.ConfirmBooking(ctx, event.ID, booking.ID)
	testutils.AssertNoError(t, err)
	testutils.AssertNotNil(t, confirmed)
	testutils.AssertEqual(t, structs.BookingStatusConfirmed, confirmed.Status)
	testutils.AssertNotNil(t, confirmed.ConfirmedAt)
}

func TestBookingService_ConfirmBooking_WrongEvent(t *testing.T) {
	testDB, bookingService, _, eventService, user, event := setupBookingServiceTest(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()


	event2, err := eventService.CreateEvent(ctx, &structs.CreateEventRequest{
		Name:       "Another Event",
		EventDate:  time.Now().UTC().Add(48 * time.Hour),
		TotalSeats: 50,
	})
	testutils.AssertNoError(t, err)


	req := &structs.CreateBookingRequest{
		UserEmail:  user.Email,
		UserName:   user.Name,
		SeatsCount: 2,
	}
	booking, err := bookingService.CreateBooking(ctx, event.ID, req)
	testutils.AssertNoError(t, err)


	_, err = bookingService.ConfirmBooking(ctx, event2.ID, booking.ID)
	testutils.AssertError(t, err)
}

func TestBookingService_CancelBooking(t *testing.T) {
	testDB, bookingService, _, _, user, event := setupBookingServiceTest(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()


	req := &structs.CreateBookingRequest{
		UserEmail:  user.Email,
		UserName:   user.Name,
		SeatsCount: 2,
	}
	booking, err := bookingService.CreateBooking(ctx, event.ID, req)
	testutils.AssertNoError(t, err)


	err = bookingService.CancelBooking(ctx, booking.ID, structs.CancellationReasonUserCancelled)
	testutils.AssertNoError(t, err)


	updatedEvent, err := testDB.DB.Master.QueryContext(ctx, "SELECT available_seats FROM events WHERE id = $1", event.ID)
	testutils.AssertNoError(t, err)
	defer updatedEvent.Close()

	var availableSeats int
	if updatedEvent.Next() {
		err = updatedEvent.Scan(&availableSeats)
		testutils.AssertNoError(t, err)
		testutils.AssertEqual(t, 100, availableSeats)
	}
}

func TestBookingService_GetEventBookings(t *testing.T) {
	testDB, bookingService, _, _, user, event := setupBookingServiceTest(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()


	for i := 0; i < 3; i++ {
		req := &structs.CreateBookingRequest{
			UserEmail:  user.Email,
			UserName:   user.Name,
			SeatsCount: 1,
		}
		_, err := bookingService.CreateBooking(ctx, event.ID, req)
		testutils.AssertNoError(t, err)
	}


	bookings, total, err := bookingService.GetEventBookings(ctx, event.ID, 1, 10)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, 3, total)
	testutils.AssertEqual(t, 3, len(bookings))
}

func TestBookingService_GetUserBookings(t *testing.T) {
	testDB, bookingService, _, _, user, event := setupBookingServiceTest(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()


	req := &structs.CreateBookingRequest{
		UserEmail:  user.Email,
		UserName:   user.Name,
		SeatsCount: 2,
	}
	_, err := bookingService.CreateBooking(ctx, event.ID, req)
	testutils.AssertNoError(t, err)


	bookings, err := bookingService.GetUserBookings(ctx, user.Email)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, 1, len(bookings))
}

func TestBookingService_ProcessExpiredBookings(t *testing.T) {
	testDB, bookingService, _, _, user, event := setupBookingServiceTest(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()


	expiredBooking := testutils.CreateExpiredBooking(event.ID, user.ID, user.Email, user.Name, 5)

	bookingRepo := repositories.NewBookingRepository(testDB.DB)
	err := bookingRepo.Create(ctx, expiredBooking)
	testutils.AssertNoError(t, err)


	eventRepo := repositories.NewEventRepository(testDB.DB)
	err = eventRepo.UpdateAvailableSeats(ctx, event.ID, -5)
	testutils.AssertNoError(t, err)


	count, err := bookingService.ProcessExpiredBookings(ctx)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, 1, count)


	cancelled, err := bookingRepo.GetByID(ctx, expiredBooking.ID)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, structs.BookingStatusCancelled, cancelled.Status)


	updatedEvent, err := eventRepo.GetByID(ctx, event.ID)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, 100, updatedEvent.AvailableSeats)
}
