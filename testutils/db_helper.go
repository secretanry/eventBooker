package testutils

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/wb-go/wbf/dbpg"
)

// TestDB wraps a test database connection
type TestDB struct {
	DB     *dbpg.DB
	DSN    string
	DBName string
}

// SetupTestDB creates a test database and returns a connection
func SetupTestDB(t *testing.T) *TestDB {
	t.Helper()

	dbName := fmt.Sprintf("eventbooker_test_%d", time.Now().UnixNano())
	masterDSN := "host=localhost user=postgres password=password dbname=postgres port=5432 sslmode=disable"

	// Connect to postgres database to create test database
	db, err := sql.Open("postgres", masterDSN)
	if err != nil {
		t.Skipf("PostgreSQL not available (run 'make docker-up' first): %v", err)
		return nil
	}

	// Test connection
	if err := db.Ping(); err != nil {
		db.Close()
		t.Skipf("PostgreSQL not available (run 'make docker-up' first): %v", err)
		return nil
	}
	defer db.Close()

	// Create test database
	_, err = db.Exec(fmt.Sprintf("CREATE DATABASE %s", dbName))
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	// Connect to test database
	testDSN := fmt.Sprintf("host=localhost user=postgres password=password dbname=%s port=5432 sslmode=disable", dbName)
	opts := &dbpg.Options{
		MaxOpenConns: 5,
		MaxIdleConns: 2,
	}

	testDB, err := dbpg.New(testDSN, []string{testDSN}, opts)
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// Create schema
	if err := createSchema(testDB); err != nil {
		t.Fatalf("Failed to create schema: %v", err)
	}

	return &TestDB{
		DB:     testDB,
		DSN:    testDSN,
		DBName: dbName,
	}
}

// TeardownTestDB drops the test database
func (tdb *TestDB) TeardownTestDB(t *testing.T) {
	t.Helper()

	// Close test database connection
	if tdb.DB != nil {
		if tdb.DB.Master != nil {
			tdb.DB.Master.Close()
		}
		for _, slave := range tdb.DB.Slaves {
			if slave != nil {
				slave.Close()
			}
		}
	}

	// Connect to postgres to drop test database
	masterDSN := "host=localhost user=postgres password=password dbname=postgres port=5432 sslmode=disable"
	db, err := sql.Open("postgres", masterDSN)
	if err != nil {
		t.Logf("Failed to connect to postgres for cleanup: %v", err)
		return
	}
	defer db.Close()

	// Force drop
	_, err = db.Exec(fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", tdb.DBName))
	if err != nil {
		t.Logf("Failed to drop test database: %v", err)
	}
}

// CleanupTables truncates all tables for test isolation
func (tdb *TestDB) CleanupTables(t *testing.T) {
	t.Helper()

	ctx := context.Background()
	tables := []string{"bookings", "events", "users"}

	for _, table := range tables {
		_, err := tdb.DB.Master.ExecContext(ctx, fmt.Sprintf("TRUNCATE TABLE %s CASCADE", table))
		if err != nil {
			t.Fatalf("Failed to truncate table %s: %v", table, err)
		}
	}
}

// createSchema creates the database schema for tests
func createSchema(db *dbpg.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id VARCHAR(36) PRIMARY KEY,
		email VARCHAR(255) UNIQUE NOT NULL,
		name VARCHAR(255) NOT NULL,
		phone VARCHAR(50),
		telegram_id VARCHAR(100),
		created_at TIMESTAMPTZ NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
	);

	CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
	CREATE INDEX IF NOT EXISTS idx_users_telegram_id ON users(telegram_id);

	CREATE TABLE IF NOT EXISTS events (
		id VARCHAR(36) PRIMARY KEY,
		name VARCHAR(500) NOT NULL,
		description TEXT,
		event_date TIMESTAMPTZ NOT NULL,
		total_seats INTEGER NOT NULL,
		available_seats INTEGER NOT NULL,
		booking_timeout_minutes INTEGER NOT NULL DEFAULT 15,
		requires_confirmation BOOLEAN NOT NULL DEFAULT TRUE,
		status VARCHAR(50) NOT NULL DEFAULT 'active',
		created_at TIMESTAMPTZ NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
		metadata JSONB,
		CONSTRAINT total_seats_positive CHECK (total_seats > 0),
		CONSTRAINT available_seats_valid CHECK (available_seats >= 0 AND available_seats <= total_seats)
	);

	CREATE INDEX IF NOT EXISTS idx_events_event_date ON events(event_date);
	CREATE INDEX IF NOT EXISTS idx_events_status ON events(status);
	CREATE INDEX IF NOT EXISTS idx_events_available_seats ON events(available_seats);

	CREATE TABLE IF NOT EXISTS bookings (
		id VARCHAR(36) PRIMARY KEY,
		event_id VARCHAR(36) NOT NULL REFERENCES events(id) ON DELETE CASCADE,
		user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		user_email VARCHAR(255) NOT NULL,
		user_name VARCHAR(255) NOT NULL,
		seats_count INTEGER NOT NULL DEFAULT 1,
		status VARCHAR(50) NOT NULL DEFAULT 'pending',
		created_at TIMESTAMPTZ NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
		confirmed_at TIMESTAMPTZ NULL,
		cancelled_at TIMESTAMPTZ NULL,
		expires_at TIMESTAMPTZ NOT NULL,
		cancellation_reason VARCHAR(500),
		metadata JSONB,
		CONSTRAINT seats_count_positive CHECK (seats_count > 0)
	);

	CREATE INDEX IF NOT EXISTS idx_bookings_event_id ON bookings(event_id);
	CREATE INDEX IF NOT EXISTS idx_bookings_user_id ON bookings(user_id);
	CREATE INDEX IF NOT EXISTS idx_bookings_status ON bookings(status);
	CREATE INDEX IF NOT EXISTS idx_bookings_expires_at ON bookings(expires_at);
	CREATE INDEX IF NOT EXISTS idx_bookings_user_email ON bookings(user_email);
	CREATE INDEX IF NOT EXISTS idx_bookings_status_expires ON bookings(status, expires_at);
	`

	_, err := db.Master.Exec(schema)
	return err
}
