package services

import (
	"context"
	"fmt"

	"github.com/rs/zerolog/log"

	"base/modules/config"
	"base/structs"
)


type notificationService struct {
	config *config.Config
}


func NewNotificationService(cfg *config.Config) NotificationService {
	return &notificationService{
		config: cfg,
	}
}


func (s *notificationService) SendBookingConfirmation(ctx context.Context, booking *structs.Booking, event *structs.Event) error {

	log.Info().
		Str("booking_id", booking.ID).
		Str("event_id", event.ID).
		Str("user_email", booking.UserEmail).
		Str("event_name", event.Name).
		Time("expires_at", booking.ExpiresAt).
		Msg("Booking confirmation notification")






	message := fmt.Sprintf(
		"Booking Confirmation\n\n"+
			"Hello %s,\n\n"+
			"Your booking for '%s' has been created!\n"+
			"Booking ID: %s\n"+
			"Seats: %d\n"+
			"Event Date: %s\n"+
			"Please confirm your booking before: %s\n\n"+
			"If you don't confirm, your booking will be automatically cancelled.",
		booking.UserName,
		event.Name,
		booking.ID,
		booking.SeatsCount,
		event.EventDate.Format("2006-01-02 15:04"),
		booking.ExpiresAt.Format("2006-01-02 15:04"),
	)

	log.Debug().Str("message", message).Msg("Notification message")

	return nil
}


func (s *notificationService) SendBookingCancellation(ctx context.Context, booking *structs.Booking, event *structs.Event, reason string) error {
	log.Info().
		Str("booking_id", booking.ID).
		Str("event_id", event.ID).
		Str("user_email", booking.UserEmail).
		Str("reason", reason).
		Msg("Booking cancellation notification")

	message := fmt.Sprintf(
		"Booking Cancelled\n\n"+
			"Hello %s,\n\n"+
			"Your booking for '%s' has been cancelled.\n"+
			"Booking ID: %s\n"+
			"Reason: %s\n\n"+
			"If you still want to attend, please create a new booking.",
		booking.UserName,
		event.Name,
		booking.ID,
		reason,
	)

	log.Debug().Str("message", message).Msg("Notification message")

	return nil
}


func (s *notificationService) SendBookingExpiration(ctx context.Context, booking *structs.Booking, event *structs.Event) error {
	log.Info().
		Str("booking_id", booking.ID).
		Str("event_id", event.ID).
		Str("user_email", booking.UserEmail).
		Msg("Booking expiration notification")

	message := fmt.Sprintf(
		"Booking Expired\n\n"+
			"Hello %s,\n\n"+
			"Your booking for '%s' has expired because it was not confirmed in time.\n"+
			"Booking ID: %s\n"+
			"Expired at: %s\n\n"+
			"If you still want to attend, please create a new booking.",
		booking.UserName,
		event.Name,
		booking.ID,
		booking.ExpiresAt.Format("2006-01-02 15:04"),
	)

	log.Debug().Str("message", message).Msg("Notification message")

	return nil
}
