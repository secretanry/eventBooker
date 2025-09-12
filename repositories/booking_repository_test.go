package repositories

import (
	"context"
	"testing"
	"time"

	"base/structs"
	"base/testutils"
)

func setupBookingTest(t *testing.T) (*TestDB, *UserRepository, *EventRepository, *BookingRepository, *structs.User, *structs.Event) {
	testDB := testutils.SetupTestDB(t)

	testDB.CleanupTables(t)

	userRepo := NewUserRepository(testDB.DB)
	eventRepo := NewEventRepository(testDB.DB)
	bookingRepo := NewBookingRepository(testDB.DB)

	ctx := context.Background()

	user := testutils.CreateTestUser("test@example.com", "Test User")
	err := userRepo.Create(ctx, user)
	testutils.AssertNoError(t, err)

	event := testutils.CreateTestEvent("Test Event", 100)
	err = eventRepo.Create(ctx, event)
	testutils.AssertNoError(t, err)

	return testDB, userRepo, eventRepo, bookingRepo, user, event
}

type TestDB = testutils.TestDB

func TestBookingRepository_Create(t *testing.T) {
	testDB, _, _, bookingRepo, user, event := setupBookingTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()

	booking := testutils.CreateTestBooking(event.ID, user.ID, user.Email, user.Name, 2)

	err := bookingRepo.Create(ctx, booking)
	testutils.AssertNoError(t, err)
	testutils.AssertNotNil(t, booking.ID)
	testutils.AssertEqual(t, structs.BookingStatusPending, booking.Status)
}

func TestBookingRepository_GetByID(t *testing.T) {
	testDB, _, _, bookingRepo, user, event := setupBookingTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()

	booking := testutils.CreateTestBooking(event.ID, user.ID, user.Email, user.Name, 2)
	err := bookingRepo.Create(ctx, booking)
	testutils.AssertNoError(t, err)

	retrieved, err := bookingRepo.GetByID(ctx, booking.ID)
	testutils.AssertNoError(t, err)
	testutils.AssertNotNil(t, retrieved)
	testutils.AssertEqual(t, booking.EventID, retrieved.EventID)
	testutils.AssertEqual(t, booking.UserEmail, retrieved.UserEmail)
	testutils.AssertEqual(t, booking.SeatsCount, retrieved.SeatsCount)
}

func TestBookingRepository_Update(t *testing.T) {
	testDB, _, _, bookingRepo, user, event := setupBookingTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()

	booking := testutils.CreateTestBooking(event.ID, user.ID, user.Email, user.Name, 2)
	err := bookingRepo.Create(ctx, booking)
	testutils.AssertNoError(t, err)

	booking.Status = structs.BookingStatusConfirmed
	now := time.Now().UTC()
	booking.ConfirmedAt = &now
	err = bookingRepo.Update(ctx, booking)
	testutils.AssertNoError(t, err)

	retrieved, err := bookingRepo.GetByID(ctx, booking.ID)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, structs.BookingStatusConfirmed, retrieved.Status)
	testutils.AssertNotNil(t, retrieved.ConfirmedAt)
}

func TestBookingRepository_ConfirmBooking(t *testing.T) {
	testDB, _, _, bookingRepo, user, event := setupBookingTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()

	booking := testutils.CreateTestBooking(event.ID, user.ID, user.Email, user.Name, 2)
	err := bookingRepo.Create(ctx, booking)
	testutils.AssertNoError(t, err)

	err = bookingRepo.ConfirmBooking(ctx, booking.ID)
	testutils.AssertNoError(t, err)

	retrieved, err := bookingRepo.GetByID(ctx, booking.ID)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, structs.BookingStatusConfirmed, retrieved.Status)
	testutils.AssertNotNil(t, retrieved.ConfirmedAt)
}

func TestBookingRepository_CancelBooking(t *testing.T) {
	testDB, _, _, bookingRepo, user, event := setupBookingTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()

	booking := testutils.CreateTestBooking(event.ID, user.ID, user.Email, user.Name, 2)
	err := bookingRepo.Create(ctx, booking)
	testutils.AssertNoError(t, err)

	reason := structs.CancellationReasonUserCancelled
	err = bookingRepo.CancelBooking(ctx, booking.ID, reason)
	testutils.AssertNoError(t, err)

	retrieved, err := bookingRepo.GetByID(ctx, booking.ID)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, structs.BookingStatusCancelled, retrieved.Status)
	testutils.AssertNotNil(t, retrieved.CancelledAt)
	testutils.AssertEqual(t, reason, retrieved.CancellationReason)
}

func TestBookingRepository_GetByEventID(t *testing.T) {
	testDB, _, _, bookingRepo, user, event := setupBookingTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()

	for i := 0; i < 3; i++ {
		booking := testutils.CreateTestBooking(event.ID, user.ID, user.Email, user.Name, 1)
		err := bookingRepo.Create(ctx, booking)
		testutils.AssertNoError(t, err)
	}

	bookings, total, err := bookingRepo.GetByEventID(ctx, event.ID, 10, 0)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, 3, total)
	testutils.AssertEqual(t, 3, len(bookings))
}

func TestBookingRepository_GetByUserEmail(t *testing.T) {
	testDB, _, _, bookingRepo, user, event := setupBookingTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()

	for i := 0; i < 2; i++ {
		booking := testutils.CreateTestBooking(event.ID, user.ID, user.Email, user.Name, 1)
		err := bookingRepo.Create(ctx, booking)
		testutils.AssertNoError(t, err)
	}

	bookings, err := bookingRepo.GetByUserEmail(ctx, user.Email)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, 2, len(bookings))
}

func TestBookingRepository_GetExpiredBookings(t *testing.T) {
	testDB, _, _, bookingRepo, user, event := setupBookingTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()

	expiredBooking := testutils.CreateExpiredBooking(event.ID, user.ID, user.Email, user.Name, 2)
	err := bookingRepo.Create(ctx, expiredBooking)
	testutils.AssertNoError(t, err)

	activeBooking := testutils.CreateTestBooking(event.ID, user.ID, user.Email, user.Name, 1)
	err = bookingRepo.Create(ctx, activeBooking)
	testutils.AssertNoError(t, err)

	bookings, err := bookingRepo.GetExpiredBookings(ctx, 10)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, 1, len(bookings))
	testutils.AssertEqual(t, expiredBooking.ID, bookings[0].ID)
}

func TestBookingRepository_Delete(t *testing.T) {
	testDB, _, _, bookingRepo, user, event := setupBookingTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()

	booking := testutils.CreateTestBooking(event.ID, user.ID, user.Email, user.Name, 2)
	err := bookingRepo.Create(ctx, booking)
	testutils.AssertNoError(t, err)

	err = bookingRepo.Delete(ctx, booking.ID)
	testutils.AssertNoError(t, err)

	_, err = bookingRepo.GetByID(ctx, booking.ID)
	testutils.AssertError(t, err)
}
