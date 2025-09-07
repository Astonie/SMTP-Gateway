package relay

import (
	"crypto/tls"
	"fmt"
	"net/smtp"
	"strings"
	"time"

	"smtp-gateway/internal/config"
	"smtp-gateway/internal/logging"
)

// RelayClient handles outbound SMTP relay
type RelayClient struct {
	config *config.Config
	logger *logging.Logger
}

// RelayConfig holds relay-specific configuration
type RelayConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	UseTLS   bool   `json:"use_tls"`
	Timeout  int    `json:"timeout"` // seconds
}

// Message represents an email message to be relayed
type Message struct {
	From       string
	Recipients []string
	Data       []byte
	MessageID  string
	Attempts   int
	LastError  string
	CreatedAt  time.Time
	NextRetry  time.Time
}

// NewRelayClient creates a new relay client
func NewRelayClient(cfg *config.Config, logger *logging.Logger) *RelayClient {
	return &RelayClient{
		config: cfg,
		logger: logger,
	}
}

// SendMessage sends a message via SMTP relay
func (r *RelayClient) SendMessage(msg *Message, relayConfig *RelayConfig) error {
	r.logger.LogEmailEvent(msg.MessageID, msg.From, msg.Recipients, "relay_attempt_started")

	// Connect to relay server
	addr := fmt.Sprintf("%s:%d", relayConfig.Host, relayConfig.Port)

	var auth smtp.Auth
	if relayConfig.Username != "" && relayConfig.Password != "" {
		auth = smtp.PlainAuth("", relayConfig.Username, relayConfig.Password, relayConfig.Host)
	}

	var err error
	if relayConfig.UseTLS {
		// Use TLS connection
		tlsConfig := &tls.Config{
			ServerName: relayConfig.Host,
			MinVersion: tls.VersionTLS12,
		}
		err = r.sendWithTLS(addr, auth, msg, tlsConfig)
	} else {
		// Use plain connection with STARTTLS if available
		err = smtp.SendMail(addr, auth, msg.From, msg.Recipients, msg.Data)
	}

	if err != nil {
		r.logger.LogEmailEvent(msg.MessageID, msg.From, msg.Recipients, fmt.Sprintf("relay_failed: %v", err))
		return fmt.Errorf("relay failed: %w", err)
	}

	r.logger.LogEmailEvent(msg.MessageID, msg.From, msg.Recipients, "relay_successful")
	return nil
}

// sendWithTLS sends message using explicit TLS connection
func (r *RelayClient) sendWithTLS(addr string, auth smtp.Auth, msg *Message, tlsConfig *tls.Config) error {
	// Create TLS connection
	conn, err := tls.Dial("tcp", addr, tlsConfig)
	if err != nil {
		return fmt.Errorf("TLS connection failed: %w", err)
	}
	defer conn.Close()

	// Create SMTP client
	client, err := smtp.NewClient(conn, tlsConfig.ServerName)
	if err != nil {
		return fmt.Errorf("SMTP client creation failed: %w", err)
	}
	defer client.Quit()

	// Authenticate if credentials provided
	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("authentication failed: %w", err)
		}
	}

	// Send mail
	if err := client.Mail(msg.From); err != nil {
		return fmt.Errorf("MAIL FROM failed: %w", err)
	}

	for _, recipient := range msg.Recipients {
		if err := client.Rcpt(recipient); err != nil {
			return fmt.Errorf("RCPT TO failed for %s: %w", recipient, err)
		}
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("DATA command failed: %w", err)
	}

	_, err = writer.Write(msg.Data)
	if err != nil {
		writer.Close()
		return fmt.Errorf("writing message data failed: %w", err)
	}

	return writer.Close()
}

// GetRelayConfig determines relay configuration for a recipient domain
func (r *RelayClient) GetRelayConfig(recipientDomain string) (*RelayConfig, error) {
	// Check for domain-specific routing
	if r.config.Routing.Routes != nil {
		if relayHost, exists := r.config.Routing.Routes[recipientDomain]; exists && relayHost != "" {
			return r.parseRelayHost(relayHost)
		}
	}

	// Use default relay if configured
	if r.config.Routing.DefaultRelay != "" {
		return r.parseRelayHost(r.config.Routing.DefaultRelay)
	}

	return nil, fmt.Errorf("no relay configuration found for domain: %s", recipientDomain)
}

// parseRelayHost parses relay host string into RelayConfig
func (r *RelayClient) parseRelayHost(relayHost string) (*RelayConfig, error) {
	return r.ParseRelayHost(relayHost)
}

// ParseRelayHost parses relay host string into RelayConfig (public method)
func (r *RelayClient) ParseRelayHost(relayHost string) (*RelayConfig, error) {
	// Format: smtp://username:password@host:port or smtps://username:password@host:port
	// Simple parsing - can be enhanced for production

	config := &RelayConfig{
		Port:    587, // Default SMTP submission port
		UseTLS:  false,
		Timeout: 30,
	}

	if strings.HasPrefix(relayHost, "smtps://") {
		config.UseTLS = true
		config.Port = 465 // Default SMTPS port
		relayHost = strings.TrimPrefix(relayHost, "smtps://")
	} else if strings.HasPrefix(relayHost, "smtp://") {
		relayHost = strings.TrimPrefix(relayHost, "smtp://")
	}

	// Parse user:pass@host:port
	parts := strings.Split(relayHost, "@")
	if len(parts) == 2 {
		// Extract credentials
		userPass := strings.Split(parts[0], ":")
		if len(userPass) == 2 {
			config.Username = userPass[0]
			config.Password = userPass[1]
		}
		relayHost = parts[1]
	}

	// Parse host:port
	hostPort := strings.Split(relayHost, ":")
	config.Host = hostPort[0]
	if len(hostPort) == 2 {
		var port int
		if _, err := fmt.Sscanf(hostPort[1], "%d", &port); err == nil {
			config.Port = port
		}
	}

	if config.Host == "" {
		return nil, fmt.Errorf("invalid relay host format: %s", relayHost)
	}

	return config, nil
}

// ExtractDomain extracts domain from email address
func ExtractDomain(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) == 2 {
		return parts[1]
	}
	return ""
}
