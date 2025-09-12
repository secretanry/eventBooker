package services

import (
	"context"
	"fmt"

	"base/modules/config"
	"base/repositories"
	"base/structs"
)


type eventService struct {
	eventRepo repositories.EventRepositoryInterface
	config    *config.Config
}


func NewEventService(eventRepo repositories.EventRepositoryInterface, cfg *config.Config) EventService {
	return &eventService{
		eventRepo: eventRepo,
		config:    cfg,
	}
}


func (s *eventService) CreateEvent(ctx context.Context, req *structs.CreateEventRequest) (*structs.Event, error) {
	event := &structs.Event{
		Name:                  req.Name,
		Description:           req.Description,
		EventDate:             req.EventDate,
		TotalSeats:            req.TotalSeats,
		BookingTimeoutMinutes: req.BookingTimeoutMinutes,
		RequiresConfirmation:  req.RequiresConfirmation,
		Metadata:              req.Metadata,
	}


	if event.BookingTimeoutMinutes == 0 {
		event.BookingTimeoutMinutes = s.config.DefaultBookingTimeoutMinutes
	}

	if err := s.eventRepo.Create(ctx, event); err != nil {
		return nil, fmt.Errorf("failed to create event: %w", err)
	}

	return event, nil
}


func (s *eventService) GetEvent(ctx context.Context, id string) (*structs.Event, error) {
	event, err := s.eventRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return event, nil
}


func (s *eventService) UpdateEvent(ctx context.Context, id string, req *structs.UpdateEventRequest) (*structs.Event, error) {
	event, err := s.eventRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}


	if req.Name != "" {
		event.Name = req.Name
	}
	if req.Description != "" {
		event.Description = req.Description
	}
	if !req.EventDate.IsZero() {
		event.EventDate = req.EventDate
	}
	if req.TotalSeats > 0 {

		diff := req.TotalSeats - event.TotalSeats
		event.TotalSeats = req.TotalSeats
		event.AvailableSeats += diff
		if event.AvailableSeats < 0 {
			event.AvailableSeats = 0
		}
	}
	if req.BookingTimeoutMinutes > 0 {
		event.BookingTimeoutMinutes = req.BookingTimeoutMinutes
	}
	if req.RequiresConfirmation != nil {
		event.RequiresConfirmation = *req.RequiresConfirmation
	}
	if req.Status != "" {
		event.Status = req.Status
	}
	if req.Metadata != nil {
		event.Metadata = req.Metadata
	}

	if err := s.eventRepo.Update(ctx, event); err != nil {
		return nil, fmt.Errorf("failed to update event: %w", err)
	}

	return event, nil
}


func (s *eventService) DeleteEvent(ctx context.Context, id string) error {
	return s.eventRepo.Delete(ctx, id)
}


func (s *eventService) ListEvents(ctx context.Context, status string, page, perPage int) ([]*structs.Event, int, error) {
	if perPage <= 0 {
		perPage = s.config.MaxEventsPerPage
	}
	if page <= 0 {
		page = 1
	}

	offset := (page - 1) * perPage

	events, total, err := s.eventRepo.List(ctx, status, perPage, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list events: %w", err)
	}

	return events, total, nil
}


func (s *eventService) GetUpcomingEvents(ctx context.Context, limit int) ([]*structs.Event, error) {
	if limit <= 0 {
		limit = 10
	}

	events, err := s.eventRepo.GetUpcomingEvents(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get upcoming events: %w", err)
	}

	return events, nil
}
