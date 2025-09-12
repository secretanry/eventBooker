package pg

import (
	"context"
	"fmt"

	"github.com/wb-go/wbf/dbpg"

	"base/modules/config"
)

type Postgres struct {
	WBF *dbpg.DB
}

func (p *Postgres) Init(_ chan error) error {
	cfg := config.GetConfig()


	masterDSN := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		cfg.DbHost, cfg.DbUser, cfg.DbPass, cfg.DbName, cfg.DbPort, cfg.DbSSLMode)


	slaveDSNs := []string{masterDSN}


	if len(cfg.DbSlaveHosts) > 0 {
		slaveDSNs = make([]string, 0, len(cfg.DbSlaveHosts))
		for i := range cfg.DbSlaveHosts {
			slaveDSN := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
				cfg.DbSlaveHosts[i],
				cfg.DbSlaveUsers[i],
				cfg.DbSlavePasses[i],
				cfg.DbSlaveNames[i],
				cfg.DbSlavePorts[i],
				cfg.DbSSLMode)
			slaveDSNs = append(slaveDSNs, slaveDSN)
		}
	}

	opts := &dbpg.Options{
		MaxOpenConns: cfg.DbMaxConns,
		MaxIdleConns: cfg.DbMaxIdleConns,
	}

	wbfDB, err := dbpg.New(masterDSN, slaveDSNs, opts)
	if err != nil {
		return fmt.Errorf("failed to initialize WBF PostgreSQL: %v", err)
	}
	p.WBF = wbfDB

	return nil
}

func (p *Postgres) SuccessfulMessage() string {
	return "Postgres successfully initialized"
}

func (p *Postgres) Shutdown(_ context.Context) error {

	if p.WBF != nil {
		if p.WBF.Master != nil {
			if err := p.WBF.Master.Close(); err != nil {
				return fmt.Errorf("failed to close WBF master connection: %v", err)
			}
		}
		for i, slave := range p.WBF.Slaves {
			if slave != nil {
				if err := slave.Close(); err != nil {
					return fmt.Errorf("failed to close WBF slave connection %d: %v", i, err)
				}
			}
		}
	}

	return nil
}

func (p *Postgres) GetWBF() *dbpg.DB {
	return p.WBF
}


func (p *Postgres) GetDB() *dbpg.DB {
	return p.WBF
}

var postgresInstance *Postgres

func SetPostgres(p *Postgres) {
	postgresInstance = p
}

func GetPostgres() *Postgres {
	return postgresInstance
}
