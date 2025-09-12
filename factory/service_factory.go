package factory

import (
	"base/modules/config"
	"base/modules/pg"
	"base/repositories"
	"base/services"
)


type ServiceFactory struct {
	config *config.Config
	db     *pg.Postgres
}


func NewServiceFactory() *ServiceFactory {
	return &ServiceFactory{
		config: config.GetConfig(),
		db:     pg.GetPostgres(),
	}
}


func (f *ServiceFactory) CreateUserService() services.UserService {
	userRepo := repositories.NewUserRepository(f.db.GetWBF())
	return services.NewUserService(userRepo)
}


func (f *ServiceFactory) CreateNotificationService() services.NotificationService {
	return services.NewNotificationService(f.config)
}


func (f *ServiceFactory) CreateEventService() services.EventService {
	eventRepo := repositories.NewEventRepository(f.db.GetWBF())
	return services.NewEventService(eventRepo, f.config)
}


func (f *ServiceFactory) CreateBookingService(userService services.UserService, notifService services.NotificationService) services.BookingService {
	bookingRepo := repositories.NewBookingRepository(f.db.GetWBF())
	eventRepo := repositories.NewEventRepository(f.db.GetWBF())
	return services.NewBookingService(bookingRepo, eventRepo, userService, notifService)
}


func (f *ServiceFactory) CreateBackgroundProcessor(bookingService services.BookingService) *services.BackgroundProcessor {
	return services.NewBackgroundProcessor(bookingService, f.config)
}
