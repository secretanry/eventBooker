package routing

import (
	"base/container"
)

func setupEventRoutes(r *Route, container *container.ServiceContainer) {
	eventHandlers := container.GetEventHandlers()


	r.Group("events", func() {
		r.Get("upcoming", eventHandlers.GetUpcomingEvents)
		r.Get("", eventHandlers.ListEvents)
		r.Post("", eventHandlers.CreateEvent)
		r.Get(":id", eventHandlers.GetEvent)
		r.Put(":id", eventHandlers.UpdateEvent)
		r.Delete(":id", eventHandlers.DeleteEvent)


		r.Post(":id/book", container.GetBookingHandlers().CreateBooking)
		r.Post(":id/confirm", container.GetBookingHandlers().ConfirmBooking)
		r.Get(":id/bookings", container.GetBookingHandlers().GetEventBookings)
	})
}
