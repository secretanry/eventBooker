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

func setupEventHandlerTest(t *testing.T) (*testutils.TestDB, *EventHandlers, *ginext.Engine) {
	testDB := testutils.SetupTestDB(t)

	eventRepo := repositories.NewEventRepository(testDB.DB)
	cfg := &config.Config{
		DefaultBookingTimeoutMinutes: 15,
		MaxEventsPerPage:             50,
	}

	eventService := services.NewEventService(eventRepo, cfg)
	handlers := NewEventHandlers(eventService)


	engine := ginext.New()
	engine.Use(func(c *ginext.Context) {
		c.Set("ApiContext", &ctxmod.ApiContext{Context: c})
		c.Next()
	})

	return testDB, handlers, engine
}

func TestEventHandlers_CreateEvent(t *testing.T) {
	testDB, handlers, engine := setupEventHandlerTest(t)
	defer testDB.TeardownTestDB(t)

	engine.POST("/events", func(c *ginext.Context) {
		apiCtx := c.MustGet("ApiContext").(*ctxmod.ApiContext)
		handlers.CreateEvent(apiCtx)
	})

	reqBody := structs.CreateEventRequest{
		Name:       "Handler Test Event",
		EventDate:  time.Now().UTC().Add(24 * time.Hour),
		TotalSeats: 100,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/events", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("Expected status 201, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	event := resp["event"].(map[string]interface{})

	if event["name"] != "Handler Test Event" {
		t.Errorf("Expected event name 'Handler Test Event', got %v", event["name"])
	}
}

func TestEventHandlers_CreateEvent_InvalidRequest(t *testing.T) {
	testDB, handlers, engine := setupEventHandlerTest(t)
	defer testDB.TeardownTestDB(t)

	engine.POST("/events", func(c *ginext.Context) {
		apiCtx := c.MustGet("ApiContext").(*ctxmod.ApiContext)
		handlers.CreateEvent(apiCtx)
	})


	reqBody := map[string]interface{}{
		"name": "Test",

	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/events", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected status 400, got %d", w.Code)
	}
}

func TestEventHandlers_GetEvent(t *testing.T) {
	testDB, handlers, engine := setupEventHandlerTest(t)
	defer testDB.TeardownTestDB(t)


	eventRepo := repositories.NewEventRepository(testDB.DB)
	event := testutils.CreateTestEvent("Test Event", 100)
	err := eventRepo.Create(context.Background(), event)
	testutils.AssertNoError(t, err)

	engine.GET("/events/:id", func(c *ginext.Context) {
		apiCtx := c.MustGet("ApiContext").(*ctxmod.ApiContext)
		handlers.GetEvent(apiCtx)
	})

	req := httptest.NewRequest("GET", "/events/"+event.ID, nil)
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	respEvent := resp["event"].(map[string]interface{})

	if respEvent["id"] != event.ID {
		t.Errorf("Expected event ID %s, got %v", event.ID, respEvent["id"])
	}
}

func TestEventHandlers_ListEvents(t *testing.T) {
	testDB, handlers, engine := setupEventHandlerTest(t)
	defer testDB.TeardownTestDB(t)


	eventRepo := repositories.NewEventRepository(testDB.DB)
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		event := testutils.CreateTestEvent("Event", 100)
		err := eventRepo.Create(ctx, event)
		testutils.AssertNoError(t, err)
	}

	engine.GET("/events", func(c *ginext.Context) {
		apiCtx := c.MustGet("ApiContext").(*ctxmod.ApiContext)
		handlers.ListEvents(apiCtx)
	})

	req := httptest.NewRequest("GET", "/events?page=1&per_page=10", nil)
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	events := resp["events"].([]interface{})

	if len(events) != 5 {
		t.Errorf("Expected 5 events, got %d", len(events))
	}
}

func TestEventHandlers_DeleteEvent(t *testing.T) {
	testDB, handlers, engine := setupEventHandlerTest(t)
	defer testDB.TeardownTestDB(t)


	eventRepo := repositories.NewEventRepository(testDB.DB)
	event := testutils.CreateTestEvent("Test Event", 100)
	err := eventRepo.Create(context.Background(), event)
	testutils.AssertNoError(t, err)

	engine.DELETE("/events/:id", func(c *ginext.Context) {
		apiCtx := c.MustGet("ApiContext").(*ctxmod.ApiContext)
		handlers.DeleteEvent(apiCtx)
	})

	req := httptest.NewRequest("DELETE", "/events/"+event.ID, nil)
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", w.Code)
	}


	_, err = eventRepo.GetByID(context.Background(), event.ID)
	testutils.AssertError(t, err)
}
