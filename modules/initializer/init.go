package initializer

import (
	"context"
	"fmt"

	"github.com/rs/zerolog/log"

	"base/modules/config"
	"base/modules/graceful"
	"base/modules/monitoring"
	"base/modules/pg"
	"base/modules/server"
	"base/services/database"
)

var (
	initializedUnitsList []Initializable
)

func Init() {
	var err error
	err = graceful.Init()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize graceful shutdown")
	}

	unitsList := []Initializable{
		new(config.Config),
		new(monitoring.Monitoring),
	}
	initUnits(unitsList)

	optionalUnits, err := identifyOptionalUnits()
	if err != nil {
		log.Error().Err(err).Msg("Failed to identify optional units")
		graceful.DoShutdown()
		return
	}
	initUnits(optionalUnits)

	serverUnit := new(server.Server)
	if err := serverUnit.Init(make(chan error)); err != nil {
		log.Error().Err(err).Msg("Failed to initialize server")
		graceful.DoShutdown()
	} else {
		initializedUnitsList = append(initializedUnitsList, serverUnit)
		log.Info().Msg(serverUnit.SuccessfulMessage())
	}

	if mon := monitoring.GetMonitoring(); mon != nil {
		healthChecker := mon.GetHealthChecker()
		if healthChecker != nil {

			if dbInstance := database.GetWBFDatabase(); dbInstance != nil {
				healthChecker.SetDatabase(dbInstance)
			}
		}
	}
}

func Shutdown(ctx context.Context) {

	for _, u := range initializedUnitsList {
		err := u.Shutdown(ctx)
		if err != nil {
			log.Error().Err(err).Msg("Error during shutdown")
		}
	}
}

func handleErrors(errChan chan error) {
	for {
		select {
		case <-graceful.GetContext().Done():
			return
		case err := <-errChan:
			log.Error().Err(err).Msg("Asynchronous task error")
			graceful.DoShutdown()
			return
		}
	}
}

func identifyOptionalUnits() ([]Initializable, error) {
	units := make([]Initializable, 0)
	switch config.GetConfig().DbType {
	case "postgres":
		instance := new(pg.Postgres)
		units = append(units, instance)
		pg.SetPostgres(instance)

		if database.GetWBFDatabase() == nil {
			database.SetWBFDatabase(database.NewWBFPostgres(instance))
		}
	default:
		return nil, fmt.Errorf("unknown db type: %s", config.GetConfig().DbType)
	}
	return units, nil
}

func initUnits(units []Initializable) {
	errChan := make(chan error)
	go handleErrors(errChan)
	for i := range units {
		u := units[i]
		select {
		case <-graceful.GetContext().Done():
			return
		default:
			err := u.Init(errChan)
			if err != nil {
				log.Error().Err(err).Msg("Failed to initialize unit")
				graceful.DoShutdown()
			} else {
				initializedUnitsList = append(initializedUnitsList, u)
				log.Info().Msg(u.SuccessfulMessage())
			}
		}
	}
}

type Initializable interface {
	Init(chan error) error
	SuccessfulMessage() string
	Shutdown(ctx context.Context) error
}
