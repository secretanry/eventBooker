package container

import (
	"base/factory"
	"base/handlers"
	"base/services"
)

type ServiceContainer struct {
	eventService   services.EventService
	bookingService services.BookingService
	userService    services.UserService
	notifService   services.NotificationService

	eventHandlers   *handlers.EventHandlers
	bookingHandlers *handlers.BookingHandlers

	backgroundProcessor *services.BackgroundProcessor
}

func NewServiceContainer() *ServiceContainer {

	serviceFactory := factory.NewServiceFactory()

	userService := serviceFactory.CreateUserService()
	notifService := serviceFactory.CreateNotificationService()
	eventService := serviceFactory.CreateEventService()
	bookingService := serviceFactory.CreateBookingService(userService, notifService)
	backgroundProcessor := serviceFactory.CreateBackgroundProcessor(bookingService)

	eventHandlers := handlers.NewEventHandlers(eventService)
	bookingHandlers := handlers.NewBookingHandlers(bookingService, eventService)

	return &ServiceContainer{
		eventService:        eventService,
		bookingService:      bookingService,
		userService:         userService,
		notifService:        notifService,
		eventHandlers:       eventHandlers,
		bookingHandlers:     bookingHandlers,
		backgroundProcessor: backgroundProcessor,
	}
}

func (c *ServiceContainer) GetEventService() services.EventService {
	return c.eventService
}

func (c *ServiceContainer) GetBookingService() services.BookingService {
	return c.bookingService
}

func (c *ServiceContainer) GetUserService() services.UserService {
	return c.userService
}

func (c *ServiceContainer) GetNotificationService() services.NotificationService {
	return c.notifService
}

func (c *ServiceContainer) GetEventHandlers() *handlers.EventHandlers {
	return c.eventHandlers
}

func (c *ServiceContainer) GetBookingHandlers() *handlers.BookingHandlers {
	return c.bookingHandlers
}

func (c *ServiceContainer) GetBackgroundProcessor() *services.BackgroundProcessor {
	return c.backgroundProcessor
}

func (c *ServiceContainer) Close() error {

	if c.backgroundProcessor != nil {
		c.backgroundProcessor.Stop()
	}
	return nil
}
