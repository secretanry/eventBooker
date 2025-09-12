package services

import (
	"context"
	"time"

	"github.com/rs/zerolog/log"

	"base/modules/config"
	"base/modules/graceful"
)

// BackgroundProcessor handles background tasks like processing expired bookings
type BackgroundProcessor struct {
	bookingService BookingService
	config         *config.Config
	stopChan       chan struct{}
}

// NewBackgroundProcessor creates a new background processor
func NewBackgroundProcessor(bookingService BookingService, cfg *config.Config) *BackgroundProcessor {
	return &BackgroundProcessor{
		bookingService: bookingService,
		config:         cfg,
		stopChan:       make(chan struct{}),
	}
}

// Start starts the background processor
func (p *BackgroundProcessor) Start() {
	log.Info().Msg("Starting background processor for expired bookings")

	ticker := time.NewTicker(time.Duration(p.config.BookingCheckIntervalSeconds) * time.Second)
	defer ticker.Stop()

	// Run immediately on start
	p.processExpiredBookings()

	for {
		select {
		case <-ticker.C:
			p.processExpiredBookings()
		case <-p.stopChan:
			log.Info().Msg("Stopping background processor")
			return
		case <-graceful.GetContext().Done():
			log.Info().Msg("Graceful shutdown triggered, stopping background processor")
			return
		}
	}
}

// Stop stops the background processor
func (p *BackgroundProcessor) Stop() {
	close(p.stopChan)
}

// processExpiredBookings processes expired bookings
func (p *BackgroundProcessor) processExpiredBookings() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	log.Debug().Msg("Processing expired bookings")

	count, err := p.bookingService.ProcessExpiredBookings(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to process expired bookings")
		return
	}

	if count > 0 {
		log.Info().Int("count", count).Msg("Processed expired bookings")
	} else {
		log.Debug().Msg("No expired bookings to process")
	}
}
