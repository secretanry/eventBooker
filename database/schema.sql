-- Database schema for EventBooker service
-- This schema is used with WBF's dbpg for PostgreSQL

-- Create users table
CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(36) PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    phone VARCHAR(50),
    telegram_id VARCHAR(100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
);

-- Create events table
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

-- Create bookings table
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

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_telegram_id ON users(telegram_id);

CREATE INDEX IF NOT EXISTS idx_events_event_date ON events(event_date);
CREATE INDEX IF NOT EXISTS idx_events_status ON events(status);
CREATE INDEX IF NOT EXISTS idx_events_available_seats ON events(available_seats);

CREATE INDEX IF NOT EXISTS idx_bookings_event_id ON bookings(event_id);
CREATE INDEX IF NOT EXISTS idx_bookings_user_id ON bookings(user_id);
CREATE INDEX IF NOT EXISTS idx_bookings_status ON bookings(status);
CREATE INDEX IF NOT EXISTS idx_bookings_expires_at ON bookings(expires_at);
CREATE INDEX IF NOT EXISTS idx_bookings_user_email ON bookings(user_email);

-- Create composite index for pending bookings query
CREATE INDEX IF NOT EXISTS idx_bookings_status_expires ON bookings(status, expires_at);

-- Add comments for documentation
COMMENT ON TABLE users IS 'Stores user information for event bookings';
COMMENT ON COLUMN users.id IS 'Unique identifier for the user';
COMMENT ON COLUMN users.email IS 'User email address (unique)';
COMMENT ON COLUMN users.name IS 'Full name of the user';
COMMENT ON COLUMN users.phone IS 'Optional phone number';
COMMENT ON COLUMN users.telegram_id IS 'Optional Telegram user ID for notifications';

COMMENT ON TABLE events IS 'Stores information about events available for booking';
COMMENT ON COLUMN events.id IS 'Unique identifier for the event';
COMMENT ON COLUMN events.name IS 'Name of the event';
COMMENT ON COLUMN events.description IS 'Detailed description of the event';
COMMENT ON COLUMN events.event_date IS 'When the event takes place';
COMMENT ON COLUMN events.total_seats IS 'Total number of seats available';
COMMENT ON COLUMN events.available_seats IS 'Current number of available seats';
COMMENT ON COLUMN events.booking_timeout_minutes IS 'How long a booking is held before expiring (in minutes)';
COMMENT ON COLUMN events.requires_confirmation IS 'Whether bookings require payment confirmation';
COMMENT ON COLUMN events.status IS 'Event status (active, cancelled, completed)';

COMMENT ON TABLE bookings IS 'Stores booking information for events';
COMMENT ON COLUMN bookings.id IS 'Unique identifier for the booking';
COMMENT ON COLUMN bookings.event_id IS 'Reference to the event being booked';
COMMENT ON COLUMN bookings.user_id IS 'Reference to the user making the booking';
COMMENT ON COLUMN bookings.user_email IS 'Email of the user (denormalized for quick access)';
COMMENT ON COLUMN bookings.user_name IS 'Name of the user (denormalized for quick access)';
COMMENT ON COLUMN bookings.seats_count IS 'Number of seats being booked';
COMMENT ON COLUMN bookings.status IS 'Booking status (pending, confirmed, cancelled, expired)';
COMMENT ON COLUMN bookings.confirmed_at IS 'When the booking was confirmed/paid';
COMMENT ON COLUMN bookings.cancelled_at IS 'When the booking was cancelled';
COMMENT ON COLUMN bookings.expires_at IS 'When the booking will expire if not confirmed';
COMMENT ON COLUMN bookings.cancellation_reason IS 'Reason for cancellation (e.g., "expired", "user_cancelled")';

