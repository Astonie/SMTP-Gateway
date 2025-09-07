package logging

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smtp-gateway/internal/config"

	"github.com/sirupsen/logrus"
)

func TestNewLogger(t *testing.T) {
	tests := []struct {
		name      string
		config    *config.LoggingConfig
		expectErr bool
	}{
		{
			name: "valid json logger to stdout",
			config: &config.LoggingConfig{
				Level:  "INFO",
				Format: "json",
				Output: "stdout",
			},
			expectErr: false,
		},
		{
			name: "valid text logger to stderr",
			config: &config.LoggingConfig{
				Level:  "DEBUG",
				Format: "text",
				Output: "stderr",
			},
			expectErr: false,
		},
		{
			name: "invalid log level",
			config: &config.LoggingConfig{
				Level:  "INVALID",
				Format: "json",
				Output: "stdout",
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, err := NewLogger(tt.config)
			if tt.expectErr {
				if err == nil {
					t.Error("Expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if logger == nil {
				t.Error("Expected logger, got nil")
				return
			}

			// Test log level
			expectedLevel, _ := logrus.ParseLevel(strings.ToLower(tt.config.Level))
			if logger.GetLevel() != expectedLevel {
				t.Errorf("Expected log level %v, got %v", expectedLevel, logger.GetLevel())
			}

			// Test formatter type
			switch strings.ToLower(tt.config.Format) {
			case "json":
				if _, ok := logger.Formatter.(*logrus.JSONFormatter); !ok {
					t.Error("Expected JSON formatter")
				}
			case "text":
				if _, ok := logger.Formatter.(*logrus.TextFormatter); !ok {
					t.Error("Expected text formatter")
				}
			}

			logger.Close()
		})
	}
}

func TestLoggerFileOutput(t *testing.T) {
	tempDir := t.TempDir()
	logFile := filepath.Join(tempDir, "test.log")

	config := &config.LoggingConfig{
		Level:  "INFO",
		Format: "json",
		Output: logFile,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// Write a test log entry
	logger.Info("test message")

	// Check if file was created and contains the message
	data, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	if !strings.Contains(string(data), "test message") {
		t.Error("Log file does not contain expected message")
	}
}

func TestLoggerInvalidFilePath(t *testing.T) {
	// Use an invalid filename character on Windows
	config := &config.LoggingConfig{
		Level:  "INFO",
		Format: "json",
		Output: "con/aux/prn/nul.log", // Invalid filename on Windows
	}

	logger, err := NewLogger(config)
	if err == nil {
		t.Error("Expected error for invalid file path")
		if logger != nil {
			logger.Close()
		}
	}
}

func TestLogSMTPEvent(t *testing.T) {
	var buf bytes.Buffer

	logger := &Logger{
		Logger: logrus.New(),
		config: &config.LoggingConfig{
			Level:  "INFO",
			Format: "json",
			Output: "stdout",
		},
	}

	logger.SetOutput(&buf)
	logger.SetFormatter(&logrus.JSONFormatter{})

	fields := map[string]interface{}{
		"client_ip": "192.168.1.1",
		"command":   "MAIL FROM",
	}

	logger.LogSMTPEvent("SMTP command received", fields)

	output := buf.String()
	if !strings.Contains(output, "SMTP command received") {
		t.Error("Log output does not contain expected message")
	}
	if !strings.Contains(output, "192.168.1.1") {
		t.Error("Log output does not contain expected client IP")
	}
	if !strings.Contains(output, "smtp") {
		t.Error("Log output does not contain event_type")
	}
}

func TestLogAuthEvent(t *testing.T) {
	var buf bytes.Buffer

	logger := &Logger{
		Logger: logrus.New(),
		config: &config.LoggingConfig{
			Level:  "INFO",
			Format: "json",
			Output: "stdout",
		},
	}

	logger.SetOutput(&buf)
	logger.SetFormatter(&logrus.JSONFormatter{})

	// Test successful auth
	logger.LogAuthEvent("testuser", true, "192.168.1.1")

	output := buf.String()
	if !strings.Contains(output, "testuser") {
		t.Error("Log output does not contain username")
	}
	if !strings.Contains(output, "success") {
		t.Error("Log output does not contain success status")
	}
	if !strings.Contains(output, "auth") {
		t.Error("Log output does not contain event_type")
	}

	// Test failed auth
	buf.Reset()
	logger.LogAuthEvent("testuser", false, "192.168.1.1")

	output = buf.String()
	if !strings.Contains(output, "failed") {
		t.Error("Log output does not contain failed status")
	}
}

func TestLogEmailEvent(t *testing.T) {
	var buf bytes.Buffer

	logger := &Logger{
		Logger: logrus.New(),
		config: &config.LoggingConfig{
			Level:  "INFO",
			Format: "json",
			Output: "stdout",
		},
	}

	logger.SetOutput(&buf)
	logger.SetFormatter(&logrus.JSONFormatter{})

	recipients := []string{"user1@example.com", "user2@example.com"}
	logger.LogEmailEvent("msg123", "sender@example.com", recipients, "accepted")

	output := buf.String()
	if !strings.Contains(output, "msg123") {
		t.Error("Log output does not contain message ID")
	}
	if !strings.Contains(output, "sender@example.com") {
		t.Error("Log output does not contain sender")
	}
	if !strings.Contains(output, "user1@example.com") {
		t.Error("Log output does not contain recipients")
	}
	if !strings.Contains(output, "accepted") {
		t.Error("Log output does not contain action")
	}
	if !strings.Contains(output, "email") {
		t.Error("Log output does not contain event_type")
	}
}

func TestLogConnectionEvent(t *testing.T) {
	var buf bytes.Buffer

	logger := &Logger{
		Logger: logrus.New(),
		config: &config.LoggingConfig{
			Level:  "INFO",
			Format: "json",
			Output: "stdout",
		},
	}

	logger.SetOutput(&buf)
	logger.SetFormatter(&logrus.JSONFormatter{})

	details := map[string]interface{}{
		"protocol": "SMTP",
		"port":     25,
	}

	logger.LogConnectionEvent("192.168.1.1", "connected", details)

	output := buf.String()
	if !strings.Contains(output, "192.168.1.1") {
		t.Error("Log output does not contain client IP")
	}
	if !strings.Contains(output, "connected") {
		t.Error("Log output does not contain event")
	}
	if !strings.Contains(output, "SMTP") {
		t.Error("Log output does not contain protocol")
	}
	if !strings.Contains(output, "connection") {
		t.Error("Log output does not contain event_type")
	}
}

func TestLogSecurityEvent(t *testing.T) {
	tests := []struct {
		name     string
		event    string
		severity string
		level    logrus.Level
	}{
		{
			name:     "high severity security event",
			event:    "Failed login attempt",
			severity: "HIGH",
			level:    logrus.ErrorLevel,
		},
		{
			name:     "medium severity security event",
			event:    "Rate limit exceeded",
			severity: "MEDIUM",
			level:    logrus.WarnLevel,
		},
		{
			name:     "low severity security event",
			event:    "New connection",
			severity: "LOW",
			level:    logrus.InfoLevel,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			logger := &Logger{
				Logger: logrus.New(),
				config: &config.LoggingConfig{
					Level:  "DEBUG", // Set to DEBUG to capture all levels
					Format: "json",
					Output: "stdout",
				},
			}

			logger.SetOutput(&buf)
			logger.SetFormatter(&logrus.JSONFormatter{})
			logger.SetLevel(logrus.DebugLevel)

			details := map[string]interface{}{
				"attempt_count": 3,
			}

			logger.LogSecurityEvent(tt.event, tt.severity, details)

			output := buf.String()
			if !strings.Contains(output, tt.event) {
				t.Errorf("Log output does not contain event: %s", tt.event)
			}
			if !strings.Contains(output, tt.severity) {
				t.Errorf("Log output does not contain severity: %s", tt.severity)
			}
			if !strings.Contains(output, "security") {
				t.Error("Log output does not contain event_type")
			}
			if !strings.Contains(output, "attempt_count") {
				t.Error("Log output does not contain details")
			}

			// Parse JSON to check log level
			var logEntry map[string]interface{}
			if err := json.Unmarshal([]byte(output), &logEntry); err != nil {
				t.Fatalf("Failed to parse JSON log output: %v", err)
			}

			expectedLevelStr := tt.level.String()
			if logEntry["level"] != expectedLevelStr {
				t.Errorf("Expected log level %s, got %v", expectedLevelStr, logEntry["level"])
			}
		})
	}
}

func TestLoggerClose(t *testing.T) {
	tempDir := t.TempDir()
	logFile := filepath.Join(tempDir, "test.log")

	config := &config.LoggingConfig{
		Level:  "INFO",
		Format: "json",
		Output: logFile,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	// Verify file is open
	if logger.file == nil {
		t.Error("Expected file to be open")
	}

	// Close logger
	err = logger.Close()
	if err != nil {
		t.Errorf("Failed to close logger: %v", err)
	}

	// Test closing logger without file
	stdoutLogger := &Logger{
		Logger: logrus.New(),
	}
	err = stdoutLogger.Close()
	if err != nil {
		t.Errorf("Failed to close stdout logger: %v", err)
	}
}
