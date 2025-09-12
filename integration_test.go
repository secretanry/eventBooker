package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/wb-go/wbf/ginext"

	"base/handlers"
	apicontext "base/modules/context"
	"base/repositories"
	"base/services"
	"base/structs"
	"base/testutils"
)


func TestMain(m *testing.M) {
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("        Integration Test Suite - Environment Setup         ")
	fmt.Println("═══════════════════════════════════════════════════════════")


	if !checkPostgresAvailable() {
		fmt.Println("❌ PostgreSQL is not available!")
		fmt.Println("")
		fmt.Println("To run integration tests, start PostgreSQL:")
		fmt.Println("  make docker-up")
		fmt.Println("  # or")
		fmt.Println("  docker-compose -f docker-compose.dev.yml up postgres -d")
		fmt.Println("")
		fmt.Println("═══════════════════════════════════════════════════════════")
		os.Exit(1)
	}

	fmt.Println("✅ PostgreSQL is available")
	fmt.Println("✅ Environment is ready")
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("")


	exitCode := m.Run()


	fmt.Println("")
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("        Integration Test Suite - Cleanup                   ")
	fmt.Println("═══════════════════════════════════════════════════════════")
	
	cleanupOrphanedTestDatabases()
	
	fmt.Println("✅ Cleanup complete")
	fmt.Println("═══════════════════════════════════════════════════════════")

	os.Exit(exitCode)
}


func checkPostgresAvailable() bool {
	dsn := "host=localhost user=postgres password=password dbname=postgres port=5432 sslmode=disable"
	
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return false
	}
	defer db.Close()


	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return false
	}

	return true
}


func cleanupOrphanedTestDatabases() {
	dsn := "host=localhost user=postgres password=password dbname=postgres port=5432 sslmode=disable"
	
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		fmt.Printf("⚠️  Could not connect for cleanup: %v\n", err)
		return
	}
	defer db.Close()


	rows, err := db.Query("SELECT datname FROM pg_database WHERE datname LIKE 'eventbooker_test_%'")
	if err != nil {
		fmt.Printf("⚠️  Could not query test databases: %v\n", err)
		return
	}
	defer rows.Close()

	var testDBs []string
	for rows.Next() {
		var dbName string
		if err := rows.Scan(&dbName); err != nil {
			continue
		}
		testDBs = append(testDBs, dbName)
	}

	if len(testDBs) == 0 {
		fmt.Println("✅ No orphaned test databases found")
		return
	}

	fmt.Printf("🧹 Found %d orphaned test database(s), cleaning up...\n", len(testDBs))


	for _, dbName := range testDBs {
		_, err := db.Exec(fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", dbName))
		if err != nil {
			fmt.Printf("⚠️  Could not drop %s: %v\n", dbName, err)
		} else {
			fmt.Printf("   ✓ Dropped %s\n", dbName)
		}
	}
}


func setupIntegrationTest(t *testing.T) (*testutils.TestDB, *ginext.Engine, *testIntegrationServices) {

	testDB := testutils.SetupTestDB(t)
	if testDB == nil {
		return nil, nil, nil
	}


	userRepo := repositories.NewUserRepository(testDB.DB)
	eventRepo := repositories.NewEventRepository(testDB.DB)
	bookingRepo := repositories.NewBookingRepository(testDB.DB)


	cfg := testutils.CreateTestConfig()
	mockNotif := testutils.NewMockNotificationService()

	userService := services.NewUserService(userRepo)
	eventService := services.NewEventService(eventRepo, cfg)
	bookingService := services.NewBookingService(bookingRepo, eventRepo, userService, mockNotif)


	eventHandlers := handlers.NewEventHandlers(eventService)
	bookingHandlers := handlers.NewBookingHandlers(bookingService, eventService)

	testServices := &testIntegrationServices{
		userService:     userService,
		eventService:    eventService,
		bookingService:  bookingService,
		eventHandlers:   eventHandlers,
		bookingHandlers: bookingHandlers,
	}


	engine := ginext.New()

	engine.Use(func(c *ginext.Context) {
		c.Set("ApiContext", &apicontext.ApiContext{Context: c})
		c.Next()
	})


	setupIntegrationRoutes(engine, eventHandlers, bookingHandlers)

	return testDB, engine, testServices
}

type testIntegrationServices struct {
	userService     services.UserService
	eventService    services.EventService
	bookingService  services.BookingService
	eventHandlers   *handlers.EventHandlers
	bookingHandlers *handlers.BookingHandlers
}

func setupIntegrationRoutes(e *ginext.Engine, eventHandlers *handlers.EventHandlers, bookingHandlers *handlers.BookingHandlers) {

	e.POST("/events", func(c *ginext.Context) {
		ctx := c.MustGet("ApiContext").(*apicontext.ApiContext)
		eventHandlers.CreateEvent(ctx)
	})
	e.GET("/events/:id", func(c *ginext.Context) {
		ctx := c.MustGet("ApiContext").(*apicontext.ApiContext)
		eventHandlers.GetEvent(ctx)
	})


	e.POST("/events/:id/book", func(c *ginext.Context) {
		ctx := c.MustGet("ApiContext").(*apicontext.ApiContext)
		bookingHandlers.CreateBooking(ctx)
	})
	e.POST("/events/:id/confirm", func(c *ginext.Context) {
		ctx := c.MustGet("ApiContext").(*apicontext.ApiContext)
		bookingHandlers.ConfirmBooking(ctx)
	})
	e.GET("/bookings/my", func(c *ginext.Context) {
		ctx := c.MustGet("ApiContext").(*apicontext.ApiContext)
		bookingHandlers.GetUserBookings(ctx)
	})
}

func TestIntegration_EventCreationAndBooking(t *testing.T) {
	testDB, engine, _ := setupIntegrationTest(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)


	eventReq := structs.CreateEventRequest{
		Name:                  "Integration Test Event",
		Description:           "This is a test event",
		EventDate:             time.Now().UTC().Add(24 * time.Hour),
		TotalSeats:            100,
		BookingTimeoutMinutes: 15,
		RequiresConfirmation:  true,
	}

	eventBody, _ := json.Marshal(eventReq)
	req := httptest.NewRequest("POST", "/events", bytes.NewBuffer(eventBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("Expected status 201, got %d: %s", w.Code, w.Body.String())
	}

	var eventResp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &eventResp)
	event := eventResp["event"].(map[string]interface{})
	eventID := event["id"].(string)


	bookingReq := structs.CreateBookingRequest{
		UserEmail:  "test@example.com",
		UserName:   "Test User",
		SeatsCount: 2,
	}

	bookingBody, _ := json.Marshal(bookingReq)
	req = httptest.NewRequest("POST", "/events/"+eventID+"/book", bytes.NewBuffer(bookingBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("Expected status 201, got %d: %s", w.Code, w.Body.String())
	}

	var bookingResp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &bookingResp)
	booking := bookingResp["booking"].(map[string]interface{})
	bookingID := booking["id"].(string)


	confirmReq := structs.ConfirmBookingRequest{
		BookingID: bookingID,
	}

	confirmBody, _ := json.Marshal(confirmReq)
	req = httptest.NewRequest("POST", "/events/"+eventID+"/confirm", bytes.NewBuffer(confirmBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d: %s", w.Code, w.Body.String())
	}


	req = httptest.NewRequest("GET", "/events/"+eventID, nil)
	w = httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", w.Code)
	}

	var getEventResp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &getEventResp)
	updatedEvent := getEventResp["event"].(map[string]interface{})
	availableSeats := int(updatedEvent["available_seats"].(float64))

	if availableSeats != 98 {
		t.Fatalf("Expected 98 available seats, got %d", availableSeats)
	}
}

func TestIntegration_GetUserBookings(t *testing.T) {
	testDB, engine, services := setupIntegrationTest(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()
	userService := services.userService
	eventService := services.eventService
	bookingService := services.bookingService


	user, err := userService.CreateUser(ctx, &structs.CreateUserRequest{
		Email: "integration@example.com",
		Name:  "Integration User",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}


	event, err := eventService.CreateEvent(ctx, &structs.CreateEventRequest{
		Name:       "Test Event",
		EventDate:  time.Now().UTC().Add(24 * time.Hour),
		TotalSeats: 100,
	})
	if err != nil {
		t.Fatalf("Failed to create event: %v", err)
	}


	_, err = bookingService.CreateBooking(ctx, event.ID, &structs.CreateBookingRequest{
		UserEmail:  user.Email,
		UserName:   user.Name,
		SeatsCount: 3,
	})
	if err != nil {
		t.Fatalf("Failed to create booking: %v", err)
	}


	req := httptest.NewRequest("GET", "/bookings/my?email="+user.Email, nil)
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	bookings := resp["bookings"].([]interface{})

	if len(bookings) != 1 {
		t.Fatalf("Expected 1 booking, got %d", len(bookings))
	}
}

func TestIntegration_ExpiredBookingWorkflow(t *testing.T) {
	testDB, _, services := setupIntegrationTest(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()
	userService := services.userService
	eventService := services.eventService
	bookingService := services.bookingService


	user, err := userService.CreateUser(ctx, &structs.CreateUserRequest{
		Email: "expired@example.com",
		Name:  "Expired User",
	})
	testutils.AssertNoError(t, err)


	event, err := eventService.CreateEvent(ctx, &structs.CreateEventRequest{
		Name:       "Test Event",
		EventDate:  time.Now().UTC().Add(24 * time.Hour),
		TotalSeats: 100,
	})
	testutils.AssertNoError(t, err)


	bookingRepo := repositories.NewBookingRepository(testDB.DB)
	expiredBooking := testutils.CreateExpiredBooking(event.ID, user.ID, user.Email, user.Name, 5)
	err = bookingRepo.Create(ctx, expiredBooking)
	testutils.AssertNoError(t, err)


	eventRepo := repositories.NewEventRepository(testDB.DB)
	err = eventRepo.UpdateAvailableSeats(ctx, event.ID, -5)
	testutils.AssertNoError(t, err)


	count, err := bookingService.ProcessExpiredBookings(ctx)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, 1, count)


	retrieved, err := bookingRepo.GetByID(ctx, expiredBooking.ID)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, structs.BookingStatusCancelled, retrieved.Status)

	updatedEvent, err := eventRepo.GetByID(ctx, event.ID)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, 100, updatedEvent.AvailableSeats)
}

func TestIntegration_ConcurrentBookings(t *testing.T) {
	testDB, _, services := setupIntegrationTest(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()
	userService := services.userService
	eventService := services.eventService
	bookingService := services.bookingService


	event, err := eventService.CreateEvent(ctx, &structs.CreateEventRequest{
		Name:       "Limited Event",
		EventDate:  time.Now().UTC().Add(24 * time.Hour),
		TotalSeats: 5,
	})
	testutils.AssertNoError(t, err)


	successCount := 0
	failureCount := 0

	type result struct {
		success bool
		err     error
	}

	results := make(chan result, 10)


	for i := 0; i < 10; i++ {
		go func(index int) {
			user, err := userService.GetOrCreateUserByEmail(ctx, "user"+string(rune(index))+"@example.com", "User "+string(rune(index)))
			if err != nil {
				results <- result{false, err}
				return
			}

			_, err = bookingService.CreateBooking(ctx, event.ID, &structs.CreateBookingRequest{
				UserEmail:  user.Email,
				UserName:   user.Name,
				SeatsCount: 1,
			})

			results <- result{err == nil, err}
		}(i)
	}


	for i := 0; i < 10; i++ {
		res := <-results
		if res.success {
			successCount++
		} else {
			failureCount++
		}
	}


	if successCount != 5 {
		t.Errorf("Expected 5 successful bookings, got %d", successCount)
	}

	if failureCount != 5 {
		t.Errorf("Expected 5 failed bookings, got %d", failureCount)
	}


	updatedEvent, err := eventService.GetEvent(ctx, event.ID)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, 0, updatedEvent.AvailableSeats)
}
