package database

import (
	"context"

	"base/structs"
)

var (
	dbInstance    Database
	wbfDbInstance WBFDatabase
)

type Database interface {
	InsertOrder(context.Context, *structs.Order) error
	GetOrderById(ctx context.Context, oid string) (*structs.Order, error)
	HealthCheck(ctx context.Context) error
}

type WBFDatabase interface {
	InsertOrderWithWBF(ctx context.Context, query string, args ...interface{}) error
	GetOrderWithWBF(ctx context.Context, query string, args ...interface{}) ([]map[string]interface{}, error)
	BatchInsertWithWBF(ctx context.Context, queries []string) error
	HealthCheck(ctx context.Context) error
}

func SetDatabase(database Database) {
	dbInstance = database
}

func GetDatabase() Database {
	return dbInstance
}

func SetWBFDatabase(database WBFDatabase) {
	wbfDbInstance = database
}

func GetWBFDatabase() WBFDatabase {
	return wbfDbInstance
}
