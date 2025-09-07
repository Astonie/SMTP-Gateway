package server

import (
	"crypto/tls"
	"fmt"
	"io"
	"time"

	"smtp-gateway/internal/auth"
	"smtp-gateway/internal/config"
	"smtp-gateway/internal/logging"
	"smtp-gateway/internal/queue"
	"smtp-gateway/internal/ratelimit"
	"smtp-gateway/internal/relay"

	"github.com/emersion/go-smtp"
	"github.com/emersion/go-sasl"
)

// Server represents the SMTP server
type Server struct {
	config        *config.Config
	logger        *logging.Logger
	authenticator *auth.Authenticator
	smtpServer    *smtp.Server
	messageQueue  *queue.MessageQueue
	rateLimiter   *ratelimit.RateLimiter
	relayClient   *relay.RelayClient
}

// Backend implements SMTP server methods
type Backend struct {
	server *Server
}

// Session represents an SMTP session
type Session struct {
	server     *Server
	clientIP   string
	username   string
	from       string
	recipients []string
	messageID  string
}

// Compile-time check to ensure Session implements both Session and AuthSession interfaces
var _ smtp.Session = (*Session)(nil)
var _ smtp.AuthSession = (*Session)(nil)

// NewServer creates a new SMTP server instance
func NewServer(cfg *config.Config) (*Server, error) {
	// Initialize logger
	logger, err := logging.NewLogger(&cfg.Logging)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}

	// Initialize authenticator
	authenticator := auth.NewAuthenticator(&cfg.Auth, logger)

	// Initialize relay client
	relayClient := relay.NewRelayClient(cfg, logger)

	// Initialize rate limiter if enabled
	var rateLimiter *ratelimit.RateLimiter
	if cfg.RateLimit.Enabled {
		rateLimitConfig := &ratelimit.RateLimitConfig{
			IPConnectionsPerMinute:     cfg.RateLimit.IPConnectionsPerMinute,
			IPMessagesPerHour:          cfg.RateLimit.IPMessagesPerHour,
			UserMessagesPerHour:        cfg.RateLimit.UserMessagesPerHour,
			UserMessagesPerDay:         cfg.RateLimit.UserMessagesPerDay,
			DomainMessagesPerHour:      cfg.RateLimit.DomainMessagesPerHour,
			GlobalConnectionsPerMinute: cfg.RateLimit.GlobalConnectionsPerMinute,
			GlobalMessagesPerHour:      cfg.RateLimit.GlobalMessagesPerHour,
			CleanupInterval:            cfg.RateLimit.CleanupInterval,
		}
		rateLimiter = ratelimit.NewRateLimiter(rateLimitConfig, logger)
	}

	// Initialize message queue if enabled
	var messageQueue *queue.MessageQueue
	if cfg.Queue.Enabled {
		queueConfig := &queue.QueueConfig{
			QueueDir:          cfg.Queue.QueueDir,
			MaxRetries:        cfg.Queue.MaxRetries,
			RetryDelay:        cfg.Queue.RetryDelay,
			MaxDelay:          cfg.Queue.MaxDelay,
			ProcessorInterval: cfg.Queue.ProcessorInterval,
		}
		messageQueue, err = queue.NewMessageQueue(queueConfig, logger)
		if err != nil {
			logger.Close()
			return nil, fmt.Errorf("failed to initialize message queue: %w", err)
		}
	}

	server := &Server{
		config:        cfg,
		logger:        logger,
		authenticator: authenticator,
		relayClient:   relayClient,
		rateLimiter:   rateLimiter,
		messageQueue:  messageQueue,
	}

	// Create SMTP server
	backend := &Backend{server: server}
	smtpServer := smtp.NewServer(backend)

	// Configure SMTP server
	smtpServer.Addr = cfg.GetServerAddr()
	smtpServer.Domain = cfg.Server.Domain
	smtpServer.ReadTimeout = cfg.Server.ReadTimeout
	smtpServer.WriteTimeout = cfg.Server.WriteTimeout
	smtpServer.MaxMessageBytes = cfg.Server.MaxMessageBytes
	smtpServer.MaxRecipients = cfg.Server.MaxRecipients
	smtpServer.AllowInsecureAuth = cfg.Server.AllowInsecureAuth

	// Configure TLS if enabled
	if cfg.TLS.Enabled {
		cert, err := tls.LoadX509KeyPair(cfg.TLS.CertFile, cfg.TLS.KeyFile)
		if err != nil {
			logger.Close()
			return nil, fmt.Errorf("failed to load TLS certificate: %w", err)
		}

		smtpServer.TLSConfig = &tls.Config{
			Certificates: []tls.Certificate{cert},
			ServerName:   cfg.Server.Domain,
		}
	}

	server.smtpServer = smtpServer

	logger.LogConnectionEvent("", "server_initialized", map[string]interface{}{
		"address":            smtpServer.Addr,
		"domain":             smtpServer.Domain,
		"tls_enabled":        cfg.TLS.Enabled,
		"auth_enabled":       cfg.Auth.Enabled,
		"queue_enabled":      cfg.Queue.Enabled,
		"rate_limit_enabled": cfg.RateLimit.Enabled,
	})

	return server, nil
}

// Start starts the SMTP server and related services
func (s *Server) Start() error {
	s.logger.LogConnectionEvent("", "server_starting", map[string]interface{}{
		"address": s.smtpServer.Addr,
	})

	// Start message queue processor if enabled
	if s.messageQueue != nil {
		s.messageQueue.Start()
	}

	return s.smtpServer.ListenAndServe()
}

// Stop stops the SMTP server and related services
func (s *Server) Stop() error {
	s.logger.LogConnectionEvent("", "server_stopping", map[string]interface{}{
		"address": s.smtpServer.Addr,
	})

	// Stop message queue processor if enabled
	if s.messageQueue != nil {
		s.messageQueue.Stop()
	}

	if err := s.smtpServer.Close(); err != nil {
		return err
	}

	return s.logger.Close()
}

// Backend methods

func (bkd *Backend) NewSession(c *smtp.Conn) (smtp.Session, error) {
	clientIP := ratelimit.ExtractIP(c.Conn().RemoteAddr().String())

	// Check rate limiting for connections if enabled
	if bkd.server.rateLimiter != nil {
		if !bkd.server.rateLimiter.CheckConnectionLimit(clientIP) {
			bkd.server.logger.LogSecurityEvent("connection_rate_limited", "MEDIUM", map[string]interface{}{
				"client_ip": clientIP,
			})
			return nil, fmt.Errorf("connection rate limit exceeded")
		}
	}

	bkd.server.logger.LogConnectionEvent(clientIP, "session_started", map[string]interface{}{
		"hostname": c.Hostname(),
	})

	return &Session{
		server:     bkd.server,
		clientIP:   clientIP,
		recipients: make([]string, 0),
		messageID:  generateMessageID(),
	}, nil
}

// Session methods

func (s *Session) Mail(from string, opts *smtp.MailOptions) error {
	s.from = from
	s.server.logger.LogSMTPEvent("MAIL FROM received", map[string]interface{}{
		"from":       from,
		"client_ip":  s.clientIP,
		"message_id": s.messageID,
	})
	return nil
}

func (s *Session) Rcpt(to string, opts *smtp.RcptOptions) error {
	s.recipients = append(s.recipients, to)
	s.server.logger.LogSMTPEvent("RCPT TO received", map[string]interface{}{
		"to":         to,
		"from":       s.from,
		"client_ip":  s.clientIP,
		"message_id": s.messageID,
	})
	return nil
}

func (s *Session) Data(r io.Reader) error {
	// Check rate limiting for messages if enabled
	if s.server.rateLimiter != nil {
		// Extract recipient domain for rate limiting
		var recipientDomain string
		if len(s.recipients) > 0 {
			recipientDomain = relay.ExtractDomain(s.recipients[0])
		}

		if !s.server.rateLimiter.CheckMessageLimit(s.clientIP, s.username, recipientDomain) {
			s.server.logger.LogSecurityEvent("message_rate_limited", "MEDIUM", map[string]interface{}{
				"client_ip":  s.clientIP,
				"username":   s.username,
				"from":       s.from,
				"recipients": s.recipients,
				"message_id": s.messageID,
			})
			return fmt.Errorf("message rate limit exceeded")
		}
	}

	// Read the message data
	data, err := io.ReadAll(r)
	if err != nil {
		s.server.logger.LogEmailEvent(s.messageID, s.from, s.recipients, "data_read_failed")
		return err
	}

	// Log the email event
	s.server.logger.LogEmailEvent(s.messageID, s.from, s.recipients, "message_received")

	// Log message size for monitoring
	s.server.logger.LogEmailEvent(s.messageID, s.from, s.recipients, fmt.Sprintf("message_size_%d_bytes", len(data)))

	// Process the email - relay to external SMTP providers
	err = s.processMessage(data)
	if err != nil {
		s.server.logger.LogEmailEvent(s.messageID, s.from, s.recipients, fmt.Sprintf("message_processing_failed: %v", err))
		return fmt.Errorf("message processing failed: %w", err)
	}

	s.server.logger.LogEmailEvent(s.messageID, s.from, s.recipients, "message_accepted")
	return nil
}

// processMessage handles message relaying and queueing
func (s *Session) processMessage(data []byte) error {
	// Create message for processing
	message := &relay.Message{
		From:       s.from,
		Recipients: s.recipients,
		Data:       data,
		MessageID:  s.messageID,
		CreatedAt:  time.Now(),
	}

	// Process each recipient (may have different relay configurations)
	recipientDomains := make(map[string][]string) // domain -> recipients
	for _, recipient := range s.recipients {
		domain := relay.ExtractDomain(recipient)
		if domain == "" {
			domain = "default"
		}
		recipientDomains[domain] = append(recipientDomains[domain], recipient)
	}

	// Process each domain separately
	for domain, recipients := range recipientDomains {
		domainMessage := &relay.Message{
			From:       message.From,
			Recipients: recipients,
			Data:       message.Data,
			MessageID:  fmt.Sprintf("%s_%s", message.MessageID, domain),
			CreatedAt:  message.CreatedAt,
		}

		// Get relay configuration for this domain
		relayConfig, err := s.server.relayClient.GetRelayConfig(domain)
		if err != nil {
			s.server.logger.LogEmailEvent(domainMessage.MessageID, domainMessage.From, domainMessage.Recipients,
				fmt.Sprintf("no_relay_config: %v", err))
			continue
		}

		// Try direct relay first, fallback to queue on failure
		err = s.server.relayClient.SendMessage(domainMessage, relayConfig)
		if err != nil {
			// If queueing is enabled, add to queue for retry
			if s.server.messageQueue != nil {
				relayHost := s.server.config.Routing.DefaultRelay
				if domainRelay, exists := s.server.config.Routing.Routes[domain]; exists {
					relayHost = domainRelay
				}

				if relayHost != "" {
					queueErr := s.server.messageQueue.Enqueue(domainMessage, relayHost)
					if queueErr != nil {
						s.server.logger.LogEmailEvent(domainMessage.MessageID, domainMessage.From, domainMessage.Recipients,
							fmt.Sprintf("queue_failed: %v", queueErr))
						return fmt.Errorf("relay failed and queue failed: relay=%v, queue=%v", err, queueErr)
					}
					s.server.logger.LogEmailEvent(domainMessage.MessageID, domainMessage.From, domainMessage.Recipients, "message_queued_for_retry")
				} else {
					return fmt.Errorf("relay failed and no relay configuration: %w", err)
				}
			} else {
				return fmt.Errorf("relay failed and queueing disabled: %w", err)
			}
		} else {
			s.server.logger.LogEmailEvent(domainMessage.MessageID, domainMessage.From, domainMessage.Recipients, "message_relayed_successfully")
		}
	}

	return nil
}

func (s *Session) Reset() {
	s.from = ""
	s.recipients = make([]string, 0)
	s.messageID = generateMessageID()

	s.server.logger.LogSMTPEvent("Session reset", map[string]interface{}{
		"client_ip":  s.clientIP,
		"message_id": s.messageID,
	})
}

func (s *Session) Logout() error {
	s.server.logger.LogConnectionEvent(s.clientIP, "session_ended", map[string]interface{}{
		"message_id": s.messageID,
	})
	return nil
}

// AuthMechanisms returns the supported authentication mechanisms
func (s *Session) AuthMechanisms() []string {
	if !s.server.config.Auth.Enabled {
		return nil
	}
	return []string{"PLAIN", "LOGIN"}
}

// Auth implements the AuthSession interface for SASL authentication
func (s *Session) Auth(mech string) (sasl.Server, error) {
	if !s.server.config.Auth.Enabled {
		return nil, smtp.ErrAuthUnsupported
	}

	switch mech {
	case "PLAIN":
		return sasl.NewPlainServer(func(identity, username, password string) error {
			// Use our existing authentication logic
			result := s.server.authenticator.AuthenticatePlain(identity, username, password, s.clientIP)
			if result.Success {
				s.username = username
				return nil
			}
			return smtp.ErrAuthFailed
		}), nil
	case "LOGIN":
		// Create a custom LOGIN server implementation since LOGIN is not directly supported
		return &loginServer{
			session: s,
			step:    0,
		}, nil
	default:
		return nil, smtp.ErrAuthUnknownMechanism
	}
}

// loginServer implements a custom LOGIN SASL server
type loginServer struct {
	session  *Session
	step     int
	username string
}

func (ls *loginServer) Next(response []byte) (challenge []byte, done bool, err error) {
	switch ls.step {
	case 0:
		// First step: send "Username:" challenge
		ls.step = 1
		return []byte("Username:"), false, nil
	case 1:
		// Second step: receive username, send "Password:" challenge
		ls.username = string(response)
		ls.step = 2
		return []byte("Password:"), false, nil
	case 2:
		// Third step: receive password, authenticate
		password := string(response)
		result := ls.session.server.authenticator.AuthenticatePlain("", ls.username, password, ls.session.clientIP)
		if result.Success {
			ls.session.username = ls.username
			return nil, true, nil
		}
		return nil, true, smtp.ErrAuthFailed
	default:
		return nil, true, smtp.ErrAuthFailed
	}
}

// AuthPlain handles PLAIN SASL authentication (deprecated - kept for backwards compatibility)
func (s *Session) AuthPlain(username, password string) error {
	if !s.server.config.Auth.Enabled {
		return nil // Authentication disabled, allow all
	}

	result := s.server.authenticator.AuthenticatePlain("", username, password, s.clientIP)
	if result.Success {
		s.username = username
		return nil
	}

	return smtp.ErrAuthFailed
}

// Login handles LOGIN SASL authentication (deprecated - kept for backwards compatibility)
func (s *Session) Login(username, password string) error {
	if !s.server.config.Auth.Enabled {
		return nil // Authentication disabled, allow all
	}

	result := s.server.authenticator.AuthenticatePlain("", username, password, s.clientIP)
	if !result.Success {
		s.server.logger.LogAuthEvent(username, false, s.clientIP)
		if result.Error != nil {
			return result.Error
		}
		return fmt.Errorf("authentication failed")
	}

	s.username = username
	s.server.logger.LogAuthEvent(username, true, s.clientIP)
	return nil
}

// Helper functions

func generateMessageID() string {
	// Simple message ID generation
	return fmt.Sprintf("msg_%d", time.Now().UnixNano())
}

// Legacy function for backward compatibility
func StartSMTPServer(addr string) error {
	cfg := config.DefaultConfig()
	cfg.Server.Host = "0.0.0.0"
	cfg.Server.Port = 2525
	if addr != "" {
		cfg.Server.Host = "0.0.0.0"
		cfg.Server.Port = 2525 // Keep default for now
	}

	server, err := NewServer(cfg)
	if err != nil {
		return err
	}

	return server.Start()
}

// GetMessageQueue returns the message queue instance
func (s *Server) GetMessageQueue() *queue.MessageQueue {
	return s.messageQueue
}

// GetRateLimiter returns the rate limiter instance
func (s *Server) GetRateLimiter() *ratelimit.RateLimiter {
	return s.rateLimiter
}

// GetRelayClient returns the relay client instance
func (s *Server) GetRelayClient() *relay.RelayClient {
	return s.relayClient
}
