package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wb-go/wbf/ginext"

	"base/modules/config"
	ctxmod "base/modules/context"
	"base/repositories"
	"base/services"
	"base/structs"
	"base/testutils"
)

func setupBookingHandlerTest(t *testing.T) (*testutils.TestDB, *BookingHandlers, *ginext.Engine, *structs.User, *structs.Event) {
	testDB := testutils.SetupTestDB(t)

	userRepo := repositories.NewUserRepository(testDB.DB)
	eventRepo := repositories.NewEventRepository(testDB.DB)
	bookingRepo := repositories.NewBookingRepository(testDB.DB)

	cfg := &config.Config{
		DefaultBookingTimeoutMinutes: 15,
		MaxEventsPerPage:             50,
	}

	mockNotif := testutils.NewMockNotificationService()
	userService := services.NewUserService(userRepo)
	eventService := services.NewEventService(eventRepo, cfg)
	bookingService := services.NewBookingService(bookingRepo, eventRepo, userService, mockNotif)

	handlers := NewBookingHandlers(bookingService, eventService)


	engine := ginext.New()
	engine.Use(func(c *ginext.Context) {
		c.Set("ApiContext", &ctxmod.ApiContext{Context: c})
		c.Next()
	})

	ctx := context.Background()


	user, err := userService.CreateUser(ctx, &structs.CreateUserRequest{
		Email: "test@example.com",
		Name:  "Test User",
	})
	testutils.AssertNoError(t, err)


	event, err := eventService.CreateEvent(ctx, &structs.CreateEventRequest{
		Name:       "Test Event",
		EventDate:  time.Now().UTC().Add(24 * time.Hour),
		TotalSeats: 100,
	})
	testutils.AssertNoError(t, err)

	return testDB, handlers, engine, user, event
}

func TestBookingHandlers_CreateBooking(t *testing.T) {
	testDB, handlers, engine, user, event := setupBookingHandlerTest(t)
	defer testDB.TeardownTestDB(t)

	engine.POST("/events/:id/book", func(c *ginext.Context) {
		apiCtx := c.MustGet("ApiContext").(*ctxmod.ApiContext)
		handlers.CreateBooking(apiCtx)
	})

	reqBody := structs.CreateBookingRequest{
		UserEmail:  user.Email,
		UserName:   user.Name,
		SeatsCount: 2,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/events/"+event.ID+"/book", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("Expected status 201, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	booking := resp["booking"].(map[string]interface{})

	if booking["seats_count"].(float64) != 2 {
		t.Errorf("Expected 2 seats, got %v", booking["seats_count"])
	}
}

func TestBookingHandlers_CreateBooking_InvalidRequest(t *testing.T) {
	testDB, handlers, engine, _, event := setupBookingHandlerTest(t)
	defer testDB.TeardownTestDB(t)

	engine.POST("/events/:id/book", func(c *ginext.Context) {
		apiCtx := c.MustGet("ApiContext").(*ctxmod.ApiContext)
		handlers.CreateBooking(apiCtx)
	})


	reqBody := map[string]interface{}{
		"seats_count": 2,

	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/events/"+event.ID+"/book", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected status 400, got %d", w.Code)
	}
}

func TestBookingHandlers_ConfirmBooking(t *testing.T) {
	testDB, handlers, engine, user, event := setupBookingHandlerTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()


	bookingRepo := repositories.NewBookingRepository(testDB.DB)
	booking := testutils.CreateTestBooking(event.ID, user.ID, user.Email, user.Name, 2)
	err := bookingRepo.Create(ctx, booking)
	testutils.AssertNoError(t, err)

	engine.POST("/events/:id/confirm", func(c *ginext.Context) {
		apiCtx := c.MustGet("ApiContext").(*ctxmod.ApiContext)
		handlers.ConfirmBooking(apiCtx)
	})

	reqBody := structs.ConfirmBookingRequest{
		BookingID: booking.ID,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/events/"+event.ID+"/confirm", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	confirmedBooking := resp["booking"].(map[string]interface{})

	if confirmedBooking["status"] != structs.BookingStatusConfirmed {
		t.Errorf("Expected status 'confirmed', got %v", confirmedBooking["status"])
	}
}

func TestBookingHandlers_CancelBooking(t *testing.T) {
	testDB, handlers, engine, user, event := setupBookingHandlerTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()


	bookingRepo := repositories.NewBookingRepository(testDB.DB)
	booking := testutils.CreateTestBooking(event.ID, user.ID, user.Email, user.Name, 2)
	err := bookingRepo.Create(ctx, booking)
	testutils.AssertNoError(t, err)

	engine.POST("/bookings/:id/cancel", func(c *ginext.Context) {
		apiCtx := c.MustGet("ApiContext").(*ctxmod.ApiContext)
		handlers.CancelBooking(apiCtx)
	})

	reqBody := structs.CancelBookingRequest{
		Reason: structs.CancellationReasonUserCancelled,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/bookings/"+booking.ID+"/cancel", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestBookingHandlers_GetBooking(t *testing.T) {
	testDB, handlers, engine, user, event := setupBookingHandlerTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()


	bookingRepo := repositories.NewBookingRepository(testDB.DB)
	booking := testutils.CreateTestBooking(event.ID, user.ID, user.Email, user.Name, 2)
	err := bookingRepo.Create(ctx, booking)
	testutils.AssertNoError(t, err)

	engine.GET("/bookings/:id", func(c *ginext.Context) {
		apiCtx := c.MustGet("ApiContext").(*ctxmod.ApiContext)
		handlers.GetBooking(apiCtx)
	})

	req := httptest.NewRequest("GET", "/bookings/"+booking.ID, nil)
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	respBooking := resp["booking"].(map[string]interface{})

	if respBooking["id"] != booking.ID {
		t.Errorf("Expected booking ID %s, got %v", booking.ID, respBooking["id"])
	}
}

func TestBookingHandlers_GetUserBookings(t *testing.T) {
	testDB, handlers, engine, user, event := setupBookingHandlerTest(t)
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()


	bookingRepo := repositories.NewBookingRepository(testDB.DB)
	for i := 0; i < 3; i++ {
		booking := testutils.CreateTestBooking(event.ID, user.ID, user.Email, user.Name, 1)
		err := bookingRepo.Create(ctx, booking)
		testutils.AssertNoError(t, err)
	}

	engine.GET("/bookings/my", func(c *ginext.Context) {
		apiCtx := c.MustGet("ApiContext").(*ctxmod.ApiContext)
		handlers.GetUserBookings(apiCtx)
	})

	req := httptest.NewRequest("GET", "/bookings/my?email="+user.Email, nil)
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	bookings := resp["bookings"].([]interface{})

	if len(bookings) != 3 {
		t.Errorf("Expected 3 bookings, got %d", len(bookings))
	}
}
