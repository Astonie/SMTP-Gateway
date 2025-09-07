package auth

import (
	"bytes"
	"strings"
	"testing"

	"smtp-gateway/internal/config"
	"smtp-gateway/internal/logging"

	"github.com/sirupsen/logrus"
)

func createTestAuthenticator(enabled bool) *Authenticator {
	cfg := &config.AuthConfig{
		Enabled:   enabled,
		Mechanism: "PLAIN",
		Users: map[string]string{
			"testuser": "testpass",
			"admin":    "adminpass",
			"user123":  "pass123",
		},
	}

	// Create a test logger that writes to a buffer
	var buf bytes.Buffer
	logger := &logging.Logger{
		Logger: logrus.New(),
	}
	logger.SetOutput(&buf)
	logger.SetFormatter(&logrus.JSONFormatter{})

	return NewAuthenticator(cfg, logger)
}

func TestNewAuthenticator(t *testing.T) {
	cfg := &config.AuthConfig{
		Enabled:   true,
		Mechanism: "PLAIN",
		Users:     make(map[string]string),
	}

	var buf bytes.Buffer
	logger := &logging.Logger{
		Logger: logrus.New(),
	}
	logger.SetOutput(&buf)

	auth := NewAuthenticator(cfg, logger)

	if auth == nil {
		t.Error("Expected authenticator, got nil")
	}
	if auth.config != cfg {
		t.Error("Config not properly assigned")
	}
	if auth.logger != logger {
		t.Error("Logger not properly assigned")
	}
}

func TestSupportedMechanisms(t *testing.T) {
	tests := []struct {
		name      string
		enabled   bool
		mechanism string
		expected  []string
	}{
		{
			name:      "disabled auth",
			enabled:   false,
			mechanism: "PLAIN",
			expected:  []string{},
		},
		{
			name:      "PLAIN mechanism",
			enabled:   true,
			mechanism: "PLAIN",
			expected:  []string{"PLAIN"},
		},
		{
			name:      "LOGIN mechanism",
			enabled:   true,
			mechanism: "LOGIN",
			expected:  []string{"LOGIN"},
		},
		{
			name:      "CRAM-MD5 mechanism",
			enabled:   true,
			mechanism: "CRAM-MD5",
			expected:  []string{"CRAM-MD5"},
		},
		{
			name:      "ALL mechanisms",
			enabled:   true,
			mechanism: "ALL",
			expected:  []string{"PLAIN", "LOGIN", "CRAM-MD5"},
		},
		{
			name:      "unknown mechanism defaults to PLAIN",
			enabled:   true,
			mechanism: "UNKNOWN",
			expected:  []string{"PLAIN"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.AuthConfig{
				Enabled:   tt.enabled,
				Mechanism: tt.mechanism,
				Users:     make(map[string]string),
			}

			var buf bytes.Buffer
			logger := &logging.Logger{
				Logger: logrus.New(),
			}
			logger.SetOutput(&buf)

			auth := NewAuthenticator(cfg, logger)
			mechanisms := auth.SupportedMechanisms()

			if len(mechanisms) != len(tt.expected) {
				t.Errorf("Expected %d mechanisms, got %d", len(tt.expected), len(mechanisms))
				return
			}

			for i, expected := range tt.expected {
				if i >= len(mechanisms) || mechanisms[i] != expected {
					t.Errorf("Expected mechanism %s at index %d, got %s", expected, i, mechanisms[i])
				}
			}
		})
	}
}

func TestAuthenticatePlain(t *testing.T) {
	tests := []struct {
		name        string
		enabled     bool
		authzid     string
		authcid     string
		passwd      string
		clientIP    string
		expectAuth  bool
		expectError bool
	}{
		{
			name:        "successful auth with valid credentials",
			enabled:     true,
			authzid:     "",
			authcid:     "testuser",
			passwd:      "testpass",
			clientIP:    "192.168.1.1",
			expectAuth:  true,
			expectError: false,
		},
		{
			name:        "failed auth with invalid password",
			enabled:     true,
			authzid:     "",
			authcid:     "testuser",
			passwd:      "wrongpass",
			clientIP:    "192.168.1.1",
			expectAuth:  false,
			expectError: true,
		},
		{
			name:        "failed auth with non-existent user",
			enabled:     true,
			authzid:     "",
			authcid:     "nonexistent",
			passwd:      "anypass",
			clientIP:    "192.168.1.1",
			expectAuth:  false,
			expectError: true,
		},
		{
			name:        "auth disabled - should succeed",
			enabled:     false,
			authzid:     "",
			authcid:     "anyuser",
			passwd:      "anypass",
			clientIP:    "192.168.1.1",
			expectAuth:  true,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := createTestAuthenticator(tt.enabled)
			result := auth.AuthenticatePlain(tt.authzid, tt.authcid, tt.passwd, tt.clientIP)

			if result.Success != tt.expectAuth {
				t.Errorf("Expected auth success %v, got %v", tt.expectAuth, result.Success)
			}

			if tt.expectError && result.Error == nil {
				t.Error("Expected error, got nil")
			}

			if !tt.expectError && result.Error != nil {
				t.Errorf("Expected no error, got: %v", result.Error)
			}

			if result.Username != tt.authcid {
				t.Errorf("Expected username %s, got %s", tt.authcid, result.Username)
			}

			if result.Mechanism != "PLAIN" {
				t.Errorf("Expected mechanism PLAIN, got %s", result.Mechanism)
			}
		})
	}
}

func TestAuthenticateLogin(t *testing.T) {
	auth := createTestAuthenticator(true)

	// Test successful login
	result := auth.AuthenticateLogin("testuser", "testpass", "192.168.1.1")
	if !result.Success {
		t.Error("Expected successful login")
	}
	if result.Error != nil {
		t.Errorf("Expected no error, got: %v", result.Error)
	}

	// Test failed login
	result = auth.AuthenticateLogin("testuser", "wrongpass", "192.168.1.1")
	if result.Success {
		t.Error("Expected failed login")
	}
	if result.Error == nil {
		t.Error("Expected error for failed login")
	}
}

func TestAuthenticateCramMD5(t *testing.T) {
	auth := createTestAuthenticator(true)

	// Generate a challenge
	challenge, err := auth.GenerateChallenge()
	if err != nil {
		t.Fatalf("Failed to generate challenge: %v", err)
	}

	// Compute the expected response
	username := "testuser"
	password := "testpass"
	expectedResponse := auth.computeCramMD5Response(password, challenge)

	// Test successful CRAM-MD5 auth
	result := auth.AuthenticateCramMD5(username, challenge, expectedResponse, "192.168.1.1")
	if !result.Success {
		t.Error("Expected successful CRAM-MD5 auth")
	}
	if result.Error != nil {
		t.Errorf("Expected no error, got: %v", result.Error)
	}
	if result.Mechanism != "CRAM-MD5" {
		t.Errorf("Expected mechanism CRAM-MD5, got %s", result.Mechanism)
	}

	// Test failed CRAM-MD5 auth with wrong response
	result = auth.AuthenticateCramMD5(username, challenge, "wrongresponse", "192.168.1.1")
	if result.Success {
		t.Error("Expected failed CRAM-MD5 auth")
	}
	if result.Error == nil {
		t.Error("Expected error for failed CRAM-MD5 auth")
	}

	// Test with non-existent user
	result = auth.AuthenticateCramMD5("nonexistent", challenge, expectedResponse, "192.168.1.1")
	if result.Success {
		t.Error("Expected failed auth for non-existent user")
	}
	if result.Error == nil {
		t.Error("Expected error for non-existent user")
	}
}

func TestGenerateChallenge(t *testing.T) {
	auth := createTestAuthenticator(true)

	challenge, err := auth.GenerateChallenge()
	if err != nil {
		t.Fatalf("Failed to generate challenge: %v", err)
	}

	if challenge == "" {
		t.Error("Expected non-empty challenge")
	}

	if !strings.HasPrefix(challenge, "<") || !strings.HasSuffix(challenge, ">") {
		t.Errorf("Challenge should be wrapped in < >: %s", challenge)
	}

	if !strings.Contains(challenge, "@smtp-gateway") {
		t.Errorf("Challenge should contain @smtp-gateway: %s", challenge)
	}

	// Generate another challenge to ensure they're different
	challenge2, err := auth.GenerateChallenge()
	if err != nil {
		t.Fatalf("Failed to generate second challenge: %v", err)
	}

	if challenge == challenge2 {
		t.Error("Challenges should be unique")
	}
}

func TestIsEnabled(t *testing.T) {
	// Test enabled auth
	auth := createTestAuthenticator(true)
	if !auth.IsEnabled() {
		t.Error("Expected auth to be enabled")
	}

	// Test disabled auth
	auth = createTestAuthenticator(false)
	if auth.IsEnabled() {
		t.Error("Expected auth to be disabled")
	}
}

func TestAddUser(t *testing.T) {
	auth := createTestAuthenticator(true)

	// Test successful user addition
	err := auth.AddUser("newuser", "newpass")
	if err != nil {
		t.Errorf("Failed to add user: %v", err)
	}

	// Verify user was added
	if !auth.ValidateCredentials("newuser", "newpass") {
		t.Error("Added user credentials are not valid")
	}

	// Test adding user with empty username
	err = auth.AddUser("", "password")
	if err == nil {
		t.Error("Expected error for empty username")
	}

	// Test adding user with empty password
	err = auth.AddUser("username", "")
	if err == nil {
		t.Error("Expected error for empty password")
	}

	// Test adding user when Users map is nil
	auth.config.Users = nil
	err = auth.AddUser("testuser2", "testpass2")
	if err != nil {
		t.Errorf("Failed to add user when Users map is nil: %v", err)
	}
	if auth.config.Users == nil {
		t.Error("Users map should be initialized")
	}
}

func TestRemoveUser(t *testing.T) {
	auth := createTestAuthenticator(true)

	// Test successful user removal
	err := auth.RemoveUser("testuser")
	if err != nil {
		t.Errorf("Failed to remove user: %v", err)
	}

	// Verify user was removed
	if auth.ValidateCredentials("testuser", "testpass") {
		t.Error("Removed user credentials should not be valid")
	}

	// Test removing non-existent user
	err = auth.RemoveUser("nonexistent")
	if err == nil {
		t.Error("Expected error for non-existent user")
	}

	// Test removing user with empty username
	err = auth.RemoveUser("")
	if err == nil {
		t.Error("Expected error for empty username")
	}

	// Test removing user when Users map is nil
	auth.config.Users = nil
	err = auth.RemoveUser("anyuser")
	if err == nil {
		t.Error("Expected error when Users map is nil")
	}
}

func TestListUsers(t *testing.T) {
	auth := createTestAuthenticator(true)

	users := auth.ListUsers()
	expectedCount := 3 // testuser, admin, user123

	if len(users) != expectedCount {
		t.Errorf("Expected %d users, got %d", expectedCount, len(users))
	}

	expectedUsers := map[string]bool{
		"testuser": true,
		"admin":    true,
		"user123":  true,
	}

	for _, user := range users {
		if !expectedUsers[user] {
			t.Errorf("Unexpected user in list: %s", user)
		}
	}

	// Test with nil Users map
	auth.config.Users = nil
	users = auth.ListUsers()
	if len(users) != 0 {
		t.Errorf("Expected 0 users when Users map is nil, got %d", len(users))
	}
}

func TestValidateCredentials(t *testing.T) {
	// Test with auth enabled
	auth := createTestAuthenticator(true)

	// Valid credentials
	if !auth.ValidateCredentials("testuser", "testpass") {
		t.Error("Expected valid credentials to be accepted")
	}

	// Invalid password
	if auth.ValidateCredentials("testuser", "wrongpass") {
		t.Error("Expected invalid password to be rejected")
	}

	// Non-existent user
	if auth.ValidateCredentials("nonexistent", "anypass") {
		t.Error("Expected non-existent user to be rejected")
	}

	// Test with auth disabled
	auth = createTestAuthenticator(false)
	if !auth.ValidateCredentials("anyuser", "anypass") {
		t.Error("Expected any credentials to be accepted when auth is disabled")
	}
}
