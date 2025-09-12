package handlers

import (
	"net/http"
	"strconv"

	"base/modules/context"
	"base/services"
	"base/structs"
)


type EventHandlers struct {
	eventService services.EventService
}


func NewEventHandlers(eventService services.EventService) *EventHandlers {
	return &EventHandlers{
		eventService: eventService,
	}
}


func (h *EventHandlers) CreateEvent(ctx *context.ApiContext) {
	var req structs.CreateEventRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	event, err := h.eventService.CreateEvent(ctx.Request.Context(), &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error":   "Failed to create event",
			"details": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, map[string]interface{}{
		"event": event.ToResponse(),
	})
}


func (h *EventHandlers) GetEvent(ctx *context.ApiContext) {
	eventID := ctx.Param("id")
	if eventID == "" {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Event ID is required",
		})
		return
	}

	event, err := h.eventService.GetEvent(ctx.Request.Context(), eventID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, map[string]interface{}{
			"error":   "Event not found",
			"details": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, map[string]interface{}{
		"event": event.ToResponse(),
	})
}


func (h *EventHandlers) UpdateEvent(ctx *context.ApiContext) {
	eventID := ctx.Param("id")
	if eventID == "" {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Event ID is required",
		})
		return
	}

	var req structs.UpdateEventRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	event, err := h.eventService.UpdateEvent(ctx.Request.Context(), eventID, &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error":   "Failed to update event",
			"details": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, map[string]interface{}{
		"event": event.ToResponse(),
	})
}


func (h *EventHandlers) DeleteEvent(ctx *context.ApiContext) {
	eventID := ctx.Param("id")
	if eventID == "" {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Event ID is required",
		})
		return
	}

	if err := h.eventService.DeleteEvent(ctx.Request.Context(), eventID); err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error":   "Failed to delete event",
			"details": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, map[string]interface{}{
		"message": "Event deleted successfully",
	})
}


func (h *EventHandlers) ListEvents(ctx *context.ApiContext) {

	status := ctx.Query("status")
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(ctx.DefaultQuery("per_page", "20"))

	events, total, err := h.eventService.ListEvents(ctx.Request.Context(), status, page, perPage)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error":   "Failed to list events",
			"details": err.Error(),
		})
		return
	}


	eventResponses := make([]*structs.EventResponse, len(events))
	for i, event := range events {
		eventResponses[i] = event.ToResponse()
	}

	totalPages := (total + perPage - 1) / perPage

	ctx.JSON(http.StatusOK, map[string]interface{}{
		"events": eventResponses,
		"pagination": map[string]interface{}{
			"total":       total,
			"page":        page,
			"per_page":    perPage,
			"total_pages": totalPages,
		},
	})
}


func (h *EventHandlers) GetUpcomingEvents(ctx *context.ApiContext) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	events, err := h.eventService.GetUpcomingEvents(ctx.Request.Context(), limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error":   "Failed to get upcoming events",
			"details": err.Error(),
		})
		return
	}


	eventResponses := make([]*structs.EventResponse, len(events))
	for i, event := range events {
		eventResponses[i] = event.ToResponse()
	}

	ctx.JSON(http.StatusOK, map[string]interface{}{
		"events": eventResponses,
		"total":  len(eventResponses),
	})
}
