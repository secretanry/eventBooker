package routing

import (
	"base/container"
)

func setupBookingRoutes(r *Route, container *container.ServiceContainer) {
	bookingHandlers := container.GetBookingHandlers()


	r.Group("bookings", func() {
		r.Get("my", bookingHandlers.GetUserBookings)
		r.Get(":id", bookingHandlers.GetBooking)
		r.Post(":id/cancel", bookingHandlers.CancelBooking)
	})
}
