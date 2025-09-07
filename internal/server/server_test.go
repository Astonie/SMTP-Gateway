package server

import (
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"smtp-gateway/internal/config"

	"github.com/emersion/go-smtp"
)

func createTestConfig() *config.Config {
	cfg := config.DefaultConfig()
	cfg.Server.Host = "127.0.0.1"
	cfg.Server.Port = 0 // Use dynamic port for testing
	cfg.Server.Domain = "test.example.com"
	cfg.Auth.Enabled = true
	cfg.Auth.Users = map[string]string{
		"testuser": "testpass",
	}
	cfg.Logging.Output = "stderr" // Send logs to stderr for tests
	return cfg
}

func TestNewServer(t *testing.T) {
	cfg := createTestConfig()

	server, err := NewServer(cfg)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	defer server.Stop()

	if server == nil {
		t.Error("Expected server, got nil")
	}
	if server.config != cfg {
		t.Error("Config not properly assigned")
	}
	if server.logger == nil {
		t.Error("Logger not initialized")
	}
	if server.authenticator == nil {
		t.Error("Authenticator not initialized")
	}
	if server.smtpServer == nil {
		t.Error("SMTP server not initialized")
	}
}

func TestNewServerWithTLS(t *testing.T) {
	cfg := createTestConfig()
	cfg.TLS.Enabled = true
	cfg.TLS.CertFile = "nonexistent.crt"
	cfg.TLS.KeyFile = "nonexistent.key"

	// This should fail because the cert files don't exist
	_, err := NewServer(cfg)
	if err == nil {
		t.Error("Expected error for non-existent TLS certificate files")
	}
}

func TestBackendNewSession(t *testing.T) {
	cfg := createTestConfig()
	server, err := NewServer(cfg)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	defer server.Stop()

	backend := &Backend{server: server}

	// Since we can't easily mock smtp.Conn, we'll test the backend exists
	// and the NewSession method is properly defined
	if backend.server != server {
		t.Error("Backend server not properly assigned")
	}

	// Test that the method exists and can be called
	// We can't easily test without complex SMTP connection setup
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("NewSession method panicked: %v", r)
			}
		}()

		// Test method exists (this will compile if it exists)
		_ = backend.NewSession
	}()
}

func TestSessionMail(t *testing.T) {
	cfg := createTestConfig()
	server, err := NewServer(cfg)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	defer server.Stop()

	session := &Session{
		server:     server,
		clientIP:   "192.168.1.1",
		recipients: make([]string, 0),
		messageID:  "test123",
	}

	err = session.Mail("sender@example.com", &smtp.MailOptions{})
	if err != nil {
		t.Errorf("Mail command failed: %v", err)
	}

	if session.from != "sender@example.com" {
		t.Errorf("Expected from address 'sender@example.com', got '%s'", session.from)
	}
}

func TestSessionRcpt(t *testing.T) {
	cfg := createTestConfig()
	server, err := NewServer(cfg)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	defer server.Stop()

	session := &Session{
		server:     server,
		clientIP:   "192.168.1.1",
		recipients: make([]string, 0),
		messageID:  "test123",
	}

	// Add recipients
	err = session.Rcpt("user1@example.com", &smtp.RcptOptions{})
	if err != nil {
		t.Errorf("Rcpt command failed: %v", err)
	}

	err = session.Rcpt("user2@example.com", &smtp.RcptOptions{})
	if err != nil {
		t.Errorf("Rcpt command failed: %v", err)
	}

	if len(session.recipients) != 2 {
		t.Errorf("Expected 2 recipients, got %d", len(session.recipients))
	}

	expectedRecipients := []string{"user1@example.com", "user2@example.com"}
	for i, expected := range expectedRecipients {
		if i >= len(session.recipients) || session.recipients[i] != expected {
			t.Errorf("Expected recipient %s at index %d, got %s", expected, i, session.recipients[i])
		}
	}
}

func TestSessionData(t *testing.T) {
	cfg := createTestConfig()
	server, err := NewServer(cfg)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	defer server.Stop()

	session := &Session{
		server:     server,
		clientIP:   "192.168.1.1",
		from:       "sender@example.com",
		recipients: []string{"user1@example.com", "user2@example.com"},
		messageID:  "test123",
	}

	// Test with valid email data
	emailData := "Subject: Test Email\r\n\r\nThis is a test email."
	reader := strings.NewReader(emailData)

	err = session.Data(reader)
	if err != nil {
		t.Errorf("Data command failed: %v", err)
	}

	// Test with empty data
	emptyReader := strings.NewReader("")
	err = session.Data(emptyReader)
	if err != nil {
		t.Errorf("Data command with empty data failed: %v", err)
	}
}

func TestSessionReset(t *testing.T) {
	cfg := createTestConfig()
	server, err := NewServer(cfg)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	defer server.Stop()

	session := &Session{
		server:     server,
		clientIP:   "192.168.1.1",
		from:       "sender@example.com",
		recipients: []string{"user1@example.com"},
		messageID:  "test123",
	}

	originalMessageID := session.messageID

	session.Reset()

	if session.from != "" {
		t.Errorf("Expected empty from address after reset, got '%s'", session.from)
	}
	if len(session.recipients) != 0 {
		t.Errorf("Expected empty recipients after reset, got %d", len(session.recipients))
	}
	if session.messageID == originalMessageID {
		t.Error("Message ID should change after reset")
	}
	if session.messageID == "" {
		t.Error("Message ID should not be empty after reset")
	}
}

func TestSessionLogout(t *testing.T) {
	cfg := createTestConfig()
	server, err := NewServer(cfg)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	defer server.Stop()

	session := &Session{
		server:    server,
		clientIP:  "192.168.1.1",
		messageID: "test123",
	}

	err = session.Logout()
	if err != nil {
		t.Errorf("Logout failed: %v", err)
	}
}

func TestGenerateMessageID(t *testing.T) {
	id1 := generateMessageID()
	// Add a small delay to ensure different nanosecond timestamps
	time.Sleep(1 * time.Microsecond)
	id2 := generateMessageID()

	if id1 == "" {
		t.Error("Message ID should not be empty")
	}
	if id2 == "" {
		t.Error("Message ID should not be empty")
	}
	if id1 == id2 {
		t.Error("Message IDs should be unique")
	}
	if !strings.HasPrefix(id1, "msg_") {
		t.Errorf("Message ID should start with 'msg_', got: %s", id1)
	}
}

func TestStartSMTPServerLegacy(t *testing.T) {
	// Test the legacy function
	// We can't easily test the actual server start without complex setup,
	// so we'll just ensure the function exists and handles basic cases

	// This would start a server, so we'll skip the actual call
	// err := StartSMTPServer(":0")
	// The function should exist and not panic

	// Instead, let's test that the function compiles and can be called
	// We'll use a mock approach
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("StartSMTPServer panicked: %v", r)
			}
		}()

		// Test function exists (this will compile if it exists)
		_ = StartSMTPServer
	}()
}

func TestServerStartStop(t *testing.T) {
	cfg := createTestConfig()
	server, err := NewServer(cfg)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	// Start server in background
	errChan := make(chan error, 1)
	go func() {
		errChan <- server.Start()
	}()

	// Give server time to start
	time.Sleep(100 * time.Millisecond)

	// Stop server
	err = server.Stop()
	if err != nil {
		t.Errorf("Failed to stop server: %v", err)
	}

	// Check if Start() returned an error (it should return when stopped)
	select {
	case err := <-errChan:
		// This is expected when the server is stopped
		if err != nil && !strings.Contains(err.Error(), "closed") {
			t.Errorf("Unexpected error from Start(): %v", err)
		}
	case <-time.After(1 * time.Second):
		t.Error("Server did not stop within timeout")
	}
}

// Test data reader for session.Data
type mockDataReader struct {
	data   []byte
	pos    int
	failed bool
}

func (r *mockDataReader) Read(p []byte) (n int, err error) {
	if r.failed {
		return 0, fmt.Errorf("mock read error")
	}

	if r.pos >= len(r.data) {
		return 0, io.EOF
	}

	n = copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}

func TestSessionDataReadError(t *testing.T) {
	cfg := createTestConfig()
	server, err := NewServer(cfg)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	defer server.Stop()

	session := &Session{
		server:     server,
		clientIP:   "192.168.1.1",
		from:       "sender@example.com",
		recipients: []string{"user1@example.com"},
		messageID:  "test123",
	}

	// Test with failing reader
	failingReader := &mockDataReader{
		data:   []byte("test data"),
		failed: true,
	}

	err = session.Data(failingReader)
	if err == nil {
		t.Error("Expected error when data reading fails")
	}
}
