package services

import (
	"context"
	"testing"
	"time"

	"base/modules/config"
	"base/repositories"
	"base/structs"
	"base/testutils"
)

func setupEventServiceTest(t *testing.T) (*testutils.TestDB, EventService) {
	testDB := testutils.SetupTestDB(t)

	eventRepo := repositories.NewEventRepository(testDB.DB)
	cfg := &config.Config{
		DefaultBookingTimeoutMinutes: 15,
		MaxEventsPerPage:             50,
	}

	service := NewEventService(eventRepo, cfg)
	return testDB, service
}

func TestEventService_CreateEvent(t *testing.T) {
	testDB, service := setupEventServiceTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()

	req := &structs.CreateEventRequest{
		Name:                  "Test Event",
		Description:           "Test Description",
		EventDate:             time.Now().UTC().Add(24 * time.Hour),
		TotalSeats:            100,
		BookingTimeoutMinutes: 20,
		RequiresConfirmation:  true,
	}

	event, err := service.CreateEvent(ctx, req)
	testutils.AssertNoError(t, err)
	testutils.AssertNotNil(t, event)
	testutils.AssertEqual(t, req.Name, event.Name)
	testutils.AssertEqual(t, req.TotalSeats, event.TotalSeats)
	testutils.AssertEqual(t, req.TotalSeats, event.AvailableSeats)
	testutils.AssertEqual(t, structs.EventStatusActive, event.Status)
}

func TestEventService_CreateEvent_DefaultTimeout(t *testing.T) {
	testDB, service := setupEventServiceTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()

	req := &structs.CreateEventRequest{
		Name:                 "Test Event",
		EventDate:            time.Now().UTC().Add(24 * time.Hour),
		TotalSeats:           100,
		RequiresConfirmation: true,

	}

	event, err := service.CreateEvent(ctx, req)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, 15, event.BookingTimeoutMinutes)
}

func TestEventService_GetEvent(t *testing.T) {
	testDB, service := setupEventServiceTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()


	req := &structs.CreateEventRequest{
		Name:       "Test Event",
		EventDate:  time.Now().UTC().Add(24 * time.Hour),
		TotalSeats: 100,
	}
	created, err := service.CreateEvent(ctx, req)
	testutils.AssertNoError(t, err)


	event, err := service.GetEvent(ctx, created.ID)
	testutils.AssertNoError(t, err)
	testutils.AssertNotNil(t, event)
	testutils.AssertEqual(t, created.ID, event.ID)
	testutils.AssertEqual(t, created.Name, event.Name)
}

func TestEventService_UpdateEvent(t *testing.T) {
	testDB, service := setupEventServiceTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()


	req := &structs.CreateEventRequest{
		Name:       "Test Event",
		EventDate:  time.Now().UTC().Add(24 * time.Hour),
		TotalSeats: 100,
	}
	created, err := service.CreateEvent(ctx, req)
	testutils.AssertNoError(t, err)


	updateReq := &structs.UpdateEventRequest{
		Name:        "Updated Event",
		Description: "Updated Description",
		TotalSeats:  150,
	}

	updated, err := service.UpdateEvent(ctx, created.ID, updateReq)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, "Updated Event", updated.Name)
	testutils.AssertEqual(t, "Updated Description", updated.Description)
	testutils.AssertEqual(t, 150, updated.TotalSeats)
	testutils.AssertEqual(t, 150, updated.AvailableSeats)
}

func TestEventService_DeleteEvent(t *testing.T) {
	testDB, service := setupEventServiceTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()


	req := &structs.CreateEventRequest{
		Name:       "Test Event",
		EventDate:  time.Now().UTC().Add(24 * time.Hour),
		TotalSeats: 100,
	}
	created, err := service.CreateEvent(ctx, req)
	testutils.AssertNoError(t, err)


	err = service.DeleteEvent(ctx, created.ID)
	testutils.AssertNoError(t, err)


	_, err = service.GetEvent(ctx, created.ID)
	testutils.AssertError(t, err)
}

func TestEventService_ListEvents(t *testing.T) {
	testDB, service := setupEventServiceTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()


	for i := 0; i < 5; i++ {
		req := &structs.CreateEventRequest{
			Name:       "Test Event",
			EventDate:  time.Now().UTC().Add(24 * time.Hour),
			TotalSeats: 100,
		}
		_, err := service.CreateEvent(ctx, req)
		testutils.AssertNoError(t, err)
	}


	events, total, err := service.ListEvents(ctx, "", 1, 10)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, 5, total)
	testutils.AssertEqual(t, 5, len(events))
}

func TestEventService_GetUpcomingEvents(t *testing.T) {
	testDB, service := setupEventServiceTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()


	for i := 0; i < 3; i++ {
		req := &structs.CreateEventRequest{
			Name:       "Future Event",
			EventDate:  time.Now().UTC().Add(time.Duration(i+1) * 24 * time.Hour),
			TotalSeats: 100,
		}
		_, err := service.CreateEvent(ctx, req)
		testutils.AssertNoError(t, err)
	}


	events, err := service.GetUpcomingEvents(ctx, 10)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, 3, len(events))
}
