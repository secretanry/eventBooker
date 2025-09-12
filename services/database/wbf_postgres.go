package database

import (
	"context"
	"time"

	"github.com/wb-go/wbf/retry"

	"base/modules/pg"
)


type WBFPostgresDatabase struct {
	db *pg.Postgres
}

func NewWBFPostgres(postgres *pg.Postgres) *WBFPostgresDatabase {
	return &WBFPostgresDatabase{
		db: postgres,
	}
}


func (p *WBFPostgresDatabase) InsertOrderWithWBF(ctx context.Context, query string, args ...interface{}) error {
	wbfDB := p.db.GetWBF()
	if wbfDB == nil {
		return ErrDataInvalid{"WBF database not initialized"}
	}


	retryStrategy := retry.Strategy{
		Attempts: 3,
		Delay:    time.Second,
		Backoff:  2,
	}

	_, err := wbfDB.ExecWithRetry(ctx, retryStrategy, query, args...)
	if err != nil {
		return ErrDataInvalid{err.Error()}
	}

	return nil
}


func (p *WBFPostgresDatabase) GetOrderWithWBF(ctx context.Context, query string, args ...interface{}) ([]map[string]interface{}, error) {
	wbfDB := p.db.GetWBF()
	if wbfDB == nil {
		return nil, ErrDataInvalid{"WBF database not initialized"}
	}


	retryStrategy := retry.Strategy{
		Attempts: 3,
		Delay:    time.Second,
		Backoff:  2,
	}

	rows, err := wbfDB.QueryWithRetry(ctx, retryStrategy, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {


		results = append(results, make(map[string]interface{}))
	}

	return results, nil
}


func (p *WBFPostgresDatabase) BatchInsertWithWBF(ctx context.Context, queries []string) error {
	wbfDB := p.db.GetWBF()
	if wbfDB == nil {
		return ErrDataInvalid{"WBF database not initialized"}
	}


	ch := make(chan string)


	go wbfDB.BatchExec(ctx, ch)


	for _, query := range queries {
		select {
		case ch <- query:
		case <-ctx.Done():
			close(ch)
			return ctx.Err()
		}
	}


	close(ch)

	return nil
}


func (p *WBFPostgresDatabase) HealthCheck(ctx context.Context) error {
	wbfDB := p.db.GetWBF()
	if wbfDB == nil {
		return ErrDataInvalid{"WBF database not initialized"}
	}


	_, err := wbfDB.ExecWithRetry(ctx, retry.Strategy{
		Attempts: 1,
		Delay:    time.Second,
		Backoff:  1,
	}, "SELECT 1")

	return err
}
