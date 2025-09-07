package logging

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"smtp-gateway/internal/config"

	"github.com/sirupsen/logrus"
)

// Logger wraps logrus.Logger with SMTP gateway specific functionality
type Logger struct {
	*logrus.Logger
	config *config.LoggingConfig
	file   *os.File
}

// NewLogger creates a new logger instance based on configuration
func NewLogger(cfg *config.LoggingConfig) (*Logger, error) {
	logger := &Logger{
		Logger: logrus.New(),
		config: cfg,
	}

	// Set log level
	level, err := logrus.ParseLevel(strings.ToLower(cfg.Level))
	if err != nil {
		return nil, err
	}
	logger.SetLevel(level)

	// Set log format
	switch strings.ToLower(cfg.Format) {
	case "json":
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
		})
	case "text":
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: time.RFC3339,
		})
	}

	// Set output destination
	output, err := logger.getOutput(cfg.Output)
	if err != nil {
		return nil, err
	}
	logger.SetOutput(output)

	return logger, nil
}

// getOutput returns the appropriate output writer based on config
func (l *Logger) getOutput(output string) (io.Writer, error) {
	switch strings.ToLower(output) {
	case "stdout":
		return os.Stdout, nil
	case "stderr":
		return os.Stderr, nil
	default:
		// Assume it's a file path
		dir := filepath.Dir(output)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, err
		}

		file, err := os.OpenFile(output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return nil, err
		}

		l.file = file
		return file, nil
	}
}

// Close closes any open file handles
func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// LogSMTPEvent logs SMTP-specific events with structured fields
func (l *Logger) LogSMTPEvent(event string, fields map[string]interface{}) {
	entry := l.WithFields(logrus.Fields(fields))
	entry.WithField("event_type", "smtp").Info(event)
}

// LogAuthEvent logs authentication events
func (l *Logger) LogAuthEvent(username string, success bool, clientIP string) {
	status := "failed"
	if success {
		status = "success"
	}

	l.WithFields(logrus.Fields{
		"event_type": "auth",
		"username":   username,
		"status":     status,
		"client_ip":  clientIP,
	}).Info("Authentication attempt")
}

// LogEmailEvent logs email processing events
func (l *Logger) LogEmailEvent(messageID, from string, recipients []string, action string) {
	l.WithFields(logrus.Fields{
		"event_type": "email",
		"message_id": messageID,
		"from":       from,
		"recipients": recipients,
		"action":     action,
	}).Info("Email processing")
}

// LogConnectionEvent logs connection events
func (l *Logger) LogConnectionEvent(clientIP, event string, details map[string]interface{}) {
	fields := logrus.Fields{
		"event_type": "connection",
		"client_ip":  clientIP,
		"event":      event,
	}

	for k, v := range details {
		fields[k] = v
	}

	l.WithFields(fields).Info("Connection event")
}

// LogSecurityEvent logs security-related events
func (l *Logger) LogSecurityEvent(event string, severity string, details map[string]interface{}) {
	fields := logrus.Fields{
		"event_type": "security",
		"severity":   severity,
	}

	for k, v := range details {
		fields[k] = v
	}

	entry := l.WithFields(fields)

	switch strings.ToUpper(severity) {
	case "HIGH", "CRITICAL":
		entry.Error(event)
	case "MEDIUM":
		entry.Warn(event)
	default:
		entry.Info(event)
	}
}

// LogSystemEvent logs system-level events
func (l *Logger) LogSystemEvent(event string, details map[string]interface{}) {
	fields := logrus.Fields{
		"event_type": "system",
	}

	for k, v := range details {
		fields[k] = v
	}

	l.WithFields(fields).Info(event)
}
