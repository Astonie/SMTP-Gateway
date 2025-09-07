package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Config represents the SMTP gateway configuration
type Config struct {
	Server    ServerConfig    `json:"server"`
	Auth      AuthConfig      `json:"auth"`
	TLS       TLSConfig       `json:"tls"`
	Logging   LoggingConfig   `json:"logging"`
	Routing   RoutingConfig   `json:"routing"`
	Queue     QueueConfig     `json:"queue"`
	RateLimit RateLimitConfig `json:"rate_limit"`
}

// ServerConfig contains SMTP server settings
type ServerConfig struct {
	Host              string        `json:"host"`
	Port              int           `json:"port"`
	Domain            string        `json:"domain"`
	MaxMessageBytes   int64         `json:"max_message_bytes"`
	MaxRecipients     int           `json:"max_recipients"`
	ReadTimeout       time.Duration `json:"read_timeout"`
	WriteTimeout      time.Duration `json:"write_timeout"`
	AllowInsecureAuth bool          `json:"allow_insecure_auth"`
}

// AuthConfig contains authentication settings
type AuthConfig struct {
	Enabled   bool              `json:"enabled"`
	Mechanism string            `json:"mechanism"` // PLAIN, LOGIN, CRAM-MD5
	Users     map[string]string `json:"users"`     // username:password
}

// TLSConfig contains TLS/SSL settings
type TLSConfig struct {
	Enabled  bool   `json:"enabled"`
	CertFile string `json:"cert_file"`
	KeyFile  string `json:"key_file"`
	MinTLS   string `json:"min_tls_version"` // 1.0, 1.1, 1.2, 1.3
}

// LoggingConfig contains logging settings
type LoggingConfig struct {
	Level  string `json:"level"`  // DEBUG, INFO, WARN, ERROR
	Format string `json:"format"` // json, text
	Output string `json:"output"` // stdout, stderr, file path
}

// RoutingConfig contains email routing settings
type RoutingConfig struct {
	DefaultRelay string            `json:"default_relay"`
	Routes       map[string]string `json:"routes"` // domain:relay
}

// QueueConfig contains message queue settings
type QueueConfig struct {
	Enabled           bool          `json:"enabled"`
	QueueDir          string        `json:"queue_dir"`
	MaxRetries        int           `json:"max_retries"`
	RetryDelay        time.Duration `json:"retry_delay"`
	MaxDelay          time.Duration `json:"max_delay"`
	ProcessorInterval time.Duration `json:"processor_interval"`
}

// RateLimitConfig contains rate limiting settings
type RateLimitConfig struct {
	Enabled                    bool          `json:"enabled"`
	IPConnectionsPerMinute     int           `json:"ip_connections_per_minute"`
	IPMessagesPerHour          int           `json:"ip_messages_per_hour"`
	UserMessagesPerHour        int           `json:"user_messages_per_hour"`
	UserMessagesPerDay         int           `json:"user_messages_per_day"`
	DomainMessagesPerHour      int           `json:"domain_messages_per_hour"`
	GlobalConnectionsPerMinute int           `json:"global_connections_per_minute"`
	GlobalMessagesPerHour      int           `json:"global_messages_per_hour"`
	CleanupInterval            time.Duration `json:"cleanup_interval"`
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Host:              "0.0.0.0",
			Port:              2525,
			Domain:            "localhost",
			MaxMessageBytes:   10 * 1024 * 1024, // 10MB
			MaxRecipients:     100,
			ReadTimeout:       30 * time.Second,
			WriteTimeout:      30 * time.Second,
			AllowInsecureAuth: false,
		},
		Auth: AuthConfig{
			Enabled:   true,
			Mechanism: "PLAIN",
			Users:     make(map[string]string),
		},
		TLS: TLSConfig{
			Enabled: false,
			MinTLS:  "1.2",
		},
		Logging: LoggingConfig{
			Level:  "INFO",
			Format: "json",
			Output: "stdout",
		},
		Routing: RoutingConfig{
			Routes: make(map[string]string),
		},
		Queue: QueueConfig{
			Enabled:           true,
			QueueDir:          "./queue",
			MaxRetries:        5,
			RetryDelay:        time.Minute,
			MaxDelay:          time.Hour,
			ProcessorInterval: 30 * time.Second,
		},
		RateLimit: RateLimitConfig{
			Enabled:                    true,
			IPConnectionsPerMinute:     60,
			IPMessagesPerHour:          100,
			UserMessagesPerHour:        500,
			UserMessagesPerDay:         2000,
			DomainMessagesPerHour:      1000,
			GlobalConnectionsPerMinute: 1000,
			GlobalMessagesPerHour:      10000,
			CleanupInterval:            time.Hour,
		},
	}
}

// LoadFromFile loads configuration from a JSON file
func LoadFromFile(path string) (*Config, error) {
	if path == "" {
		return DefaultConfig(), nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", path, err)
	}

	config := DefaultConfig()
	if err := json.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %w", path, err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return config, nil
}

// SaveToFile saves configuration to a JSON file
func (c *Config) SaveToFile(path string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file %s: %w", path, err)
	}

	return nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}

	if c.Server.Domain == "" {
		return fmt.Errorf("server domain cannot be empty")
	}

	if c.Server.MaxMessageBytes < 1024 {
		return fmt.Errorf("max_message_bytes must be at least 1024 bytes")
	}

	if c.Server.MaxRecipients < 1 {
		return fmt.Errorf("max_recipients must be at least 1")
	}

	if c.TLS.Enabled {
		if c.TLS.CertFile == "" || c.TLS.KeyFile == "" {
			return fmt.Errorf("TLS cert_file and key_file must be specified when TLS is enabled")
		}
	}

	validLogLevels := map[string]bool{"DEBUG": true, "INFO": true, "WARN": true, "ERROR": true}
	if !validLogLevels[c.Logging.Level] {
		return fmt.Errorf("invalid log level: %s", c.Logging.Level)
	}

	validLogFormats := map[string]bool{"json": true, "text": true}
	if !validLogFormats[c.Logging.Format] {
		return fmt.Errorf("invalid log format: %s", c.Logging.Format)
	}

	return nil
}

// GetServerAddr returns the server address in host:port format
func (c *Config) GetServerAddr() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}
