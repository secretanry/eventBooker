package config

import (
	"context"
	"fmt"
	"os"

	"github.com/wb-go/wbf/config"
)

var conf *Config

type Config struct {
	*config.Config
	// Application settings
	AppPort     int    `mapstructure:"APP_PORT"`
	RunMode     string `mapstructure:"RUN_MODE"`
	Environment string `mapstructure:"ENVIRONMENT"`

	// Database settings
	DbType         string `mapstructure:"DB_TYPE"`
	DbHost         string `mapstructure:"DB_HOST"`
	DbPort         int    `mapstructure:"DB_PORT"`
	DbUser         string `mapstructure:"DB_USER"`
	DbPass         string `mapstructure:"DB_PASS"`
	DbName         string `mapstructure:"DB_NAME"`
	DbSSLMode      string `mapstructure:"DB_SSL_MODE"`
	DbMaxConns     int    `mapstructure:"DB_MAX_CONNS"`
	DbMaxIdleConns int    `mapstructure:"DB_MAX_IDLE_CONNS"`

	// Database slave settings (for production)
	DbSlaveHosts  []string `mapstructure:"DB_SLAVE_HOSTS"`
	DbSlavePorts  []int    `mapstructure:"DB_SLAVE_PORTS"`
	DbSlaveUsers  []string `mapstructure:"DB_SLAVE_USERS"`
	DbSlavePasses []string `mapstructure:"DB_SLAVE_PASSES"`
	DbSlaveNames  []string `mapstructure:"DB_SLAVE_NAMES"`

	// Monitoring settings
	MetricsPort int    `mapstructure:"METRICS_PORT"`
	LogLevel    string `mapstructure:"LOG_LEVEL"`
	LogFormat   string `mapstructure:"LOG_FORMAT"`

	// Booking settings
	DefaultBookingTimeoutMinutes int `mapstructure:"DEFAULT_BOOKING_TIMEOUT_MINUTES"`
	BookingCheckIntervalSeconds  int `mapstructure:"BOOKING_CHECK_INTERVAL_SECONDS"`
	MaxEventsPerPage             int `mapstructure:"MAX_EVENTS_PER_PAGE"`

	// Email settings
	SMTPHost      string `mapstructure:"SMTP_HOST"`
	SMTPPort      int    `mapstructure:"SMTP_PORT"`
	SMTPUsername  string `mapstructure:"SMTP_USERNAME"`
	SMTPPassword  string `mapstructure:"SMTP_PASSWORD"`
	SMTPFromEmail string `mapstructure:"SMTP_FROM_EMAIL"`

	// Telegram settings
	TelegramBotToken string `mapstructure:"TELEGRAM_BOT_TOKEN"`
}

func (c *Config) Init(_ chan error) error {
	// Initialize WBF config
	c.Config = config.New()

	// Set default values first
	c.setDefaults()

	// Load configuration based on environment
	configFile := c.getConfigFile()
	if err := c.Config.Load(configFile); err != nil {
		return fmt.Errorf("error loading config from %s: %v", configFile, err)
	}

	// Unmarshal into our custom config struct
	// This will merge environment variables with file config
	// Environment variables take precedence over file values
	if err := c.Config.Unmarshal(c); err != nil {
		return fmt.Errorf("unable to decode into struct: %v", err)
	}

	// Validate configuration
	if err := c.validate(); err != nil {
		return fmt.Errorf("configuration validation failed: %v", err)
	}

	conf = c
	return nil
}

// setDefaults sets default values for configuration
func (c *Config) setDefaults() {
	// Application defaults
	if c.AppPort == 0 {
		c.AppPort = 8080
	}
	if c.RunMode == "" {
		c.RunMode = "development"
	}
	if c.Environment == "" {
		c.Environment = "development"
	}

	// Database defaults
	if c.DbType == "" {
		c.DbType = "postgres"
	}
	if c.DbHost == "" {
		c.DbHost = "localhost"
	}
	if c.DbPort == 0 {
		c.DbPort = 5432
	}
	if c.DbUser == "" {
		c.DbUser = "postgres"
	}
	if c.DbName == "" {
		c.DbName = "eventbooker"
	}
	if c.DbSSLMode == "" {
		c.DbSSLMode = "disable"
	}
	if c.DbMaxConns == 0 {
		c.DbMaxConns = 25
	}
	if c.DbMaxIdleConns == 0 {
		c.DbMaxIdleConns = 5
	}

	// Monitoring defaults
	if c.MetricsPort == 0 {
		c.MetricsPort = 8081
	}
	if c.LogLevel == "" {
		c.LogLevel = "info"
	}
	if c.LogFormat == "" {
		c.LogFormat = "json"
	}

	// Booking defaults
	if c.DefaultBookingTimeoutMinutes == 0 {
		c.DefaultBookingTimeoutMinutes = 15
	}
	if c.BookingCheckIntervalSeconds == 0 {
		c.BookingCheckIntervalSeconds = 30
	}
	if c.MaxEventsPerPage == 0 {
		c.MaxEventsPerPage = 50
	}

	// Email defaults
	if c.SMTPHost == "" {
		c.SMTPHost = "smtp.gmail.com"
	}
	if c.SMTPPort == 0 {
		c.SMTPPort = 587
	}
	if c.SMTPFromEmail == "" {
		c.SMTPFromEmail = "noreply@eventbooker.com"
	}
}

// validate validates the configuration
func (c *Config) validate() error {
	// Validate environment
	validEnvironments := []string{"development", "staging", "production"}
	if !contains(validEnvironments, c.Environment) {
		return fmt.Errorf("invalid environment: %s, must be one of %v", c.Environment, validEnvironments)
	}

	// Validate run mode
	validRunModes := []string{"development", "production", "release", "debug"}
	if c.RunMode != "" && !contains(validRunModes, c.RunMode) {
		return fmt.Errorf("invalid run mode: %s, must be one of %v", c.RunMode, validRunModes)
	}

	// Validate log level
	validLogLevels := []string{"debug", "info", "warn", "error"}
	if !contains(validLogLevels, c.LogLevel) {
		return fmt.Errorf("invalid log level: %s, must be one of %v", c.LogLevel, validLogLevels)
	}

	// Validate log format
	validLogFormats := []string{"json", "console"}
	if !contains(validLogFormats, c.LogFormat) {
		return fmt.Errorf("invalid log format: %s, must be one of %v", c.LogFormat, validLogFormats)
	}

	// Production-specific validations
	if c.Environment == "production" {
		if c.DbPass == "" {
			return fmt.Errorf("database password is required in production")
		}
	}

	return nil
}

// getConfigFile returns the appropriate config file based on environment
func (c *Config) getConfigFile() string {
	// Read ENVIRONMENT directly from OS env vars (before config is loaded)
	env := os.Getenv("ENVIRONMENT")
	if env == "" {
		env = "development" // default
	}

	// Return environment-specific config file
	switch env {
	case "production":
		return "configs/production.env"
	case "staging":
		return "configs/staging.env"
	case "development":
		return "configs/development.env"
	default:
		return "configs/development.env"
	}
}

// contains checks if a string is in a slice
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func (c *Config) SuccessfulMessage() string {
	return "Config successfully initialized"
}

func (c *Config) Shutdown(_ context.Context) error {
	return nil
}

func GetConfig() *Config {
	return conf
}
