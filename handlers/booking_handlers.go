package handlers

import (
	"net/http"
	"strconv"

	"base/modules/context"
	"base/services"
	"base/structs"
)


type BookingHandlers struct {
	bookingService services.BookingService
	eventService   services.EventService
}


func NewBookingHandlers(bookingService services.BookingService, eventService services.EventService) *BookingHandlers {
	return &BookingHandlers{
		bookingService: bookingService,
		eventService:   eventService,
	}
}


func (h *BookingHandlers) CreateBooking(ctx *context.ApiContext) {
	eventID := ctx.Param("id")
	if eventID == "" {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Event ID is required",
		})
		return
	}

	var req structs.CreateBookingRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	booking, err := h.bookingService.CreateBooking(ctx.Request.Context(), eventID, &req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":   "Failed to create booking",
			"details": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, map[string]interface{}{
		"booking": booking.ToResponse(),
		"message": "Booking created successfully. Please confirm before expiration.",
	})
}


func (h *BookingHandlers) ConfirmBooking(ctx *context.ApiContext) {
	eventID := ctx.Param("id")
	if eventID == "" {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Event ID is required",
		})
		return
	}

	var req structs.ConfirmBookingRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	booking, err := h.bookingService.ConfirmBooking(ctx.Request.Context(), eventID, req.BookingID)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":   "Failed to confirm booking",
			"details": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, map[string]interface{}{
		"booking": booking.ToResponse(),
		"message": "Booking confirmed successfully",
	})
}


func (h *BookingHandlers) CancelBooking(ctx *context.ApiContext) {
	bookingID := ctx.Param("id")
	if bookingID == "" {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Booking ID is required",
		})
		return
	}

	var req structs.CancelBookingRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {

		req.Reason = structs.CancellationReasonUserCancelled
	}

	if req.Reason == "" {
		req.Reason = structs.CancellationReasonUserCancelled
	}

	if err := h.bookingService.CancelBooking(ctx.Request.Context(), bookingID, req.Reason); err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":   "Failed to cancel booking",
			"details": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, map[string]interface{}{
		"message": "Booking cancelled successfully",
	})
}


func (h *BookingHandlers) GetBooking(ctx *context.ApiContext) {
	bookingID := ctx.Param("id")
	if bookingID == "" {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Booking ID is required",
		})
		return
	}

	booking, err := h.bookingService.GetBooking(ctx.Request.Context(), bookingID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, map[string]interface{}{
			"error":   "Booking not found",
			"details": err.Error(),
		})
		return
	}


	event, err := h.eventService.GetEvent(ctx.Request.Context(), booking.EventID)
	if err != nil {
		ctx.JSON(http.StatusOK, map[string]interface{}{
			"booking": booking.ToResponse(),
		})
		return
	}

	ctx.JSON(http.StatusOK, map[string]interface{}{
		"booking": booking.ToResponse(),
		"event":   event.ToResponse(),
	})
}


func (h *BookingHandlers) GetEventBookings(ctx *context.ApiContext) {
	eventID := ctx.Param("id")
	if eventID == "" {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Event ID is required",
		})
		return
	}

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(ctx.DefaultQuery("per_page", "50"))

	bookings, total, err := h.bookingService.GetEventBookings(ctx.Request.Context(), eventID, page, perPage)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error":   "Failed to get event bookings",
			"details": err.Error(),
		})
		return
	}


	bookingResponses := make([]*structs.BookingResponse, len(bookings))
	for i, booking := range bookings {
		bookingResponses[i] = booking.ToResponse()
	}

	totalPages := (total + perPage - 1) / perPage

	ctx.JSON(http.StatusOK, map[string]interface{}{
		"bookings": bookingResponses,
		"pagination": map[string]interface{}{
			"total":       total,
			"page":        page,
			"per_page":    perPage,
			"total_pages": totalPages,
		},
	})
}


func (h *BookingHandlers) GetUserBookings(ctx *context.ApiContext) {
	email := ctx.Query("email")
	if email == "" {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Email parameter is required",
		})
		return
	}

	bookings, err := h.bookingService.GetUserBookings(ctx.Request.Context(), email)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error":   "Failed to get user bookings",
			"details": err.Error(),
		})
		return
	}


	bookingResponses := make([]*structs.BookingResponse, len(bookings))
	for i, booking := range bookings {
		bookingResponses[i] = booking.ToResponse()
	}

	ctx.JSON(http.StatusOK, map[string]interface{}{
		"bookings": bookingResponses,
		"total":    len(bookingResponses),
	})
}
