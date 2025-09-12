package services

import (
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog/log"

	"base/repositories"
	"base/structs"
)

// bookingService implements the BookingService interface
type bookingService struct {
	bookingRepo repositories.BookingRepositoryInterface
	eventRepo   repositories.EventRepositoryInterface
	userService UserService
	notifSvc    NotificationService
}

// NewBookingService creates a new booking service
func NewBookingService(
	bookingRepo repositories.BookingRepositoryInterface,
	eventRepo repositories.EventRepositoryInterface,
	userService UserService,
	notifSvc NotificationService,
) BookingService {
	return &bookingService{
		bookingRepo: bookingRepo,
		eventRepo:   eventRepo,
		userService: userService,
		notifSvc:    notifSvc,
	}
}

// CreateBooking creates a new booking
func (s *bookingService) CreateBooking(ctx context.Context, eventID string, req *structs.CreateBookingRequest) (*structs.Booking, error) {
	// Get event
	event, err := s.eventRepo.GetByID(ctx, eventID)
	if err != nil {
		return nil, fmt.Errorf("failed to get event: %w", err)
	}

	// Check if event is active
	if event.Status != structs.EventStatusActive {
		return nil, fmt.Errorf("event is not active")
	}

	// Check if enough seats are available
	if event.AvailableSeats < req.SeatsCount {
		return nil, fmt.Errorf("not enough seats available (requested: %d, available: %d)", req.SeatsCount, event.AvailableSeats)
	}

	// Get or create user
	user, err := s.userService.GetOrCreateUserByEmail(ctx, req.UserEmail, req.UserName)
	if err != nil {
		return nil, fmt.Errorf("failed to get or create user: %w", err)
	}

	// Calculate expiration time
	expiresAt := time.Now().UTC().Add(time.Duration(event.BookingTimeoutMinutes) * time.Minute)

	// Create booking
	booking := &structs.Booking{
		EventID:    eventID,
		UserID:     user.ID,
		UserEmail:  req.UserEmail,
		UserName:   req.UserName,
		SeatsCount: req.SeatsCount,
		ExpiresAt:  expiresAt,
	}

	// Start transaction-like operations
	// Reserve seats
	if err := s.eventRepo.UpdateAvailableSeats(ctx, eventID, -req.SeatsCount); err != nil {
		return nil, fmt.Errorf("failed to reserve seats: %w", err)
	}

	// Create booking record
	if err := s.bookingRepo.Create(ctx, booking); err != nil {
		// Try to rollback seat reservation
		_ = s.eventRepo.UpdateAvailableSeats(ctx, eventID, req.SeatsCount)
		return nil, fmt.Errorf("failed to create booking: %w", err)
	}

	// Send confirmation notification (async, don't fail if this errors)
	go func() {
		if err := s.notifSvc.SendBookingConfirmation(context.Background(), booking, event); err != nil {
			log.Error().Err(err).Str("booking_id", booking.ID).Msg("Failed to send booking confirmation")
		}
	}()

	return booking, nil
}

// GetBooking retrieves a booking by ID
func (s *bookingService) GetBooking(ctx context.Context, id string) (*structs.Booking, error) {
	booking, err := s.bookingRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return booking, nil
}

// ConfirmBooking confirms a booking (payment confirmation)
func (s *bookingService) ConfirmBooking(ctx context.Context, eventID, bookingID string) (*structs.Booking, error) {
	// Get booking
	booking, err := s.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get booking: %w", err)
	}

	// Verify booking belongs to the event
	if booking.EventID != eventID {
		return nil, fmt.Errorf("booking does not belong to this event")
	}

	// Check if booking is pending
	if booking.Status != structs.BookingStatusPending {
		return nil, fmt.Errorf("booking is not in pending status (current: %s)", booking.Status)
	}

	// Check if booking has expired
	if time.Now().UTC().After(booking.ExpiresAt) {
		return nil, fmt.Errorf("booking has expired")
	}

	// Confirm booking
	if err := s.bookingRepo.ConfirmBooking(ctx, bookingID); err != nil {
		return nil, fmt.Errorf("failed to confirm booking: %w", err)
	}

	// Get updated booking
	booking, err = s.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated booking: %w", err)
	}

	return booking, nil
}

// CancelBooking cancels a booking
func (s *bookingService) CancelBooking(ctx context.Context, bookingID, reason string) error {
	// Get booking
	booking, err := s.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return fmt.Errorf("failed to get booking: %w", err)
	}

	// Check if booking can be cancelled
	if booking.Status != structs.BookingStatusPending {
		return fmt.Errorf("booking cannot be cancelled (current status: %s)", booking.Status)
	}

	// Cancel booking
	if err := s.bookingRepo.CancelBooking(ctx, bookingID, reason); err != nil {
		return fmt.Errorf("failed to cancel booking: %w", err)
	}

	// Release seats
	if err := s.eventRepo.UpdateAvailableSeats(ctx, booking.EventID, booking.SeatsCount); err != nil {
		log.Error().Err(err).Str("booking_id", bookingID).Msg("Failed to release seats after cancellation")
	}

	// Get event for notification
	event, err := s.eventRepo.GetByID(ctx, booking.EventID)
	if err != nil {
		log.Error().Err(err).Str("event_id", booking.EventID).Msg("Failed to get event for notification")
		return nil
	}

	// Send cancellation notification (async)
	go func() {
		if err := s.notifSvc.SendBookingCancellation(context.Background(), booking, event, reason); err != nil {
			log.Error().Err(err).Str("booking_id", bookingID).Msg("Failed to send cancellation notification")
		}
	}()

	return nil
}

// GetEventBookings retrieves bookings for an event
func (s *bookingService) GetEventBookings(ctx context.Context, eventID string, page, perPage int) ([]*structs.Booking, int, error) {
	if perPage <= 0 {
		perPage = 50
	}
	if page <= 0 {
		page = 1
	}

	offset := (page - 1) * perPage

	bookings, total, err := s.bookingRepo.GetByEventID(ctx, eventID, perPage, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get event bookings: %w", err)
	}

	return bookings, total, nil
}

// GetUserBookings retrieves bookings for a user by email
func (s *bookingService) GetUserBookings(ctx context.Context, email string) ([]*structs.Booking, error) {
	bookings, err := s.bookingRepo.GetByUserEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get user bookings: %w", err)
	}

	return bookings, nil
}

// ProcessExpiredBookings processes and cancels expired bookings
func (s *bookingService) ProcessExpiredBookings(ctx context.Context) (int, error) {
	// Get expired bookings
	expiredBookings, err := s.bookingRepo.GetExpiredBookings(ctx, 100)
	if err != nil {
		return 0, fmt.Errorf("failed to get expired bookings: %w", err)
	}

	count := 0
	for _, booking := range expiredBookings {
		// Cancel the booking
		if err := s.bookingRepo.CancelBooking(ctx, booking.ID, structs.CancellationReasonExpired); err != nil {
			log.Error().Err(err).Str("booking_id", booking.ID).Msg("Failed to cancel expired booking")
			continue
		}

		// Release seats
		if err := s.eventRepo.UpdateAvailableSeats(ctx, booking.EventID, booking.SeatsCount); err != nil {
			log.Error().Err(err).Str("booking_id", booking.ID).Msg("Failed to release seats for expired booking")
		}

		// Get event for notification
		event, err := s.eventRepo.GetByID(ctx, booking.EventID)
		if err != nil {
			log.Error().Err(err).Str("event_id", booking.EventID).Msg("Failed to get event for expired booking notification")
		} else {
			// Send expiration notification (async)
			go func(b *structs.Booking, e *structs.Event) {
				if err := s.notifSvc.SendBookingExpiration(context.Background(), b, e); err != nil {
					log.Error().Err(err).Str("booking_id", b.ID).Msg("Failed to send expiration notification")
				}
			}(booking, event)
		}

		count++
		log.Info().Str("booking_id", booking.ID).Str("event_id", booking.EventID).Msg("Expired booking cancelled")
	}

	return count, nil
}
