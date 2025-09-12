package testutils

import (
	"base/modules/config"
)

// CreateTestConfig creates a config instance for testing
func CreateTestConfig() *config.Config {
	return &config.Config{
		DefaultBookingTimeoutMinutes: 15,
		MaxEventsPerPage:             50,
		BookingCheckIntervalSeconds:  30,
	}
}
