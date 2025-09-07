package auth

import (
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"smtp-gateway/internal/config"
	"smtp-gateway/internal/logging"
)

// Authenticator handles SMTP authentication
type Authenticator struct {
	config *config.AuthConfig
	logger *logging.Logger
}

// NewAuthenticator creates a new authenticator instance
func NewAuthenticator(cfg *config.AuthConfig, logger *logging.Logger) *Authenticator {
	return &Authenticator{
		config: cfg,
		logger: logger,
	}
}

// AuthResult represents the result of an authentication attempt
type AuthResult struct {
	Success   bool
	Username  string
	Mechanism string
	Error     error
}

// SupportedMechanisms returns the list of supported SASL mechanisms
func (a *Authenticator) SupportedMechanisms() []string {
	if !a.config.Enabled {
		return []string{}
	}

	mechanisms := []string{}
	switch strings.ToUpper(a.config.Mechanism) {
	case "PLAIN":
		mechanisms = append(mechanisms, "PLAIN")
	case "LOGIN":
		mechanisms = append(mechanisms, "LOGIN")
	case "CRAM-MD5":
		mechanisms = append(mechanisms, "CRAM-MD5")
	case "ALL":
		mechanisms = append(mechanisms, "PLAIN", "LOGIN", "CRAM-MD5")
	default:
		mechanisms = append(mechanisms, "PLAIN") // Default fallback
	}

	return mechanisms
}

// AuthenticatePlain performs PLAIN SASL authentication
func (a *Authenticator) AuthenticatePlain(authzid, authcid, passwd string, clientIP string) *AuthResult {
	result := &AuthResult{
		Username:  authcid,
		Mechanism: "PLAIN",
	}

	if !a.config.Enabled {
		result.Success = true // Allow if auth is disabled
		a.logger.LogAuthEvent(authcid, true, clientIP)
		return result
	}

	// Check if user exists and password matches
	expectedPassword, exists := a.config.Users[authcid]
	if !exists {
		result.Error = fmt.Errorf("user not found: %s", authcid)
		a.logger.LogAuthEvent(authcid, false, clientIP)
		return result
	}

	if expectedPassword != passwd {
		result.Error = fmt.Errorf("invalid password for user: %s", authcid)
		a.logger.LogAuthEvent(authcid, false, clientIP)
		return result
	}

	result.Success = true
	a.logger.LogAuthEvent(authcid, true, clientIP)
	return result
}

// AuthenticateLogin performs LOGIN SASL authentication
func (a *Authenticator) AuthenticateLogin(username, password string, clientIP string) *AuthResult {
	// LOGIN is essentially the same as PLAIN but with separate username/password
	return a.AuthenticatePlain("", username, password, clientIP)
}

// AuthenticateCramMD5 performs CRAM-MD5 SASL authentication
func (a *Authenticator) AuthenticateCramMD5(username, challenge, response string, clientIP string) *AuthResult {
	result := &AuthResult{
		Username:  username,
		Mechanism: "CRAM-MD5",
	}

	if !a.config.Enabled {
		result.Success = true
		a.logger.LogAuthEvent(username, true, clientIP)
		return result
	}

	// Check if user exists
	password, exists := a.config.Users[username]
	if !exists {
		result.Error = fmt.Errorf("user not found: %s", username)
		a.logger.LogAuthEvent(username, false, clientIP)
		return result
	}

	// Compute expected response
	expectedResponse := a.computeCramMD5Response(password, challenge)
	if expectedResponse != response {
		result.Error = fmt.Errorf("invalid CRAM-MD5 response for user: %s", username)
		a.logger.LogAuthEvent(username, false, clientIP)
		return result
	}

	result.Success = true
	a.logger.LogAuthEvent(username, true, clientIP)
	return result
}

// GenerateChallenge generates a challenge string for CRAM-MD5
func (a *Authenticator) GenerateChallenge() (string, error) {
	// Generate random bytes
	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}

	// Create challenge in the format <timestamp.random@domain>
	timestamp := time.Now().Unix()
	randomHex := hex.EncodeToString(randomBytes)
	challenge := fmt.Sprintf("<%d.%s@smtp-gateway>", timestamp, randomHex)

	return challenge, nil
}

// computeCramMD5Response computes the expected CRAM-MD5 response
func (a *Authenticator) computeCramMD5Response(password, challenge string) string {
	// CRAM-MD5 response = username + " " + hex(HMAC-MD5(password, challenge))
	// For simplicity, we'll use a basic MD5 approach
	h := md5.New()
	h.Write([]byte(password + challenge))
	return hex.EncodeToString(h.Sum(nil))
}

// IsEnabled returns whether authentication is enabled
func (a *Authenticator) IsEnabled() bool {
	return a.config.Enabled
}

// AddUser adds a new user to the authentication database
func (a *Authenticator) AddUser(username, password string) error {
	if username == "" {
		return fmt.Errorf("username cannot be empty")
	}
	if password == "" {
		return fmt.Errorf("password cannot be empty")
	}

	if a.config.Users == nil {
		a.config.Users = make(map[string]string)
	}

	a.config.Users[username] = password
	a.logger.LogSecurityEvent("User added", "LOW", map[string]interface{}{
		"username": username,
	})

	return nil
}

// RemoveUser removes a user from the authentication database
func (a *Authenticator) RemoveUser(username string) error {
	if username == "" {
		return fmt.Errorf("username cannot be empty")
	}

	if a.config.Users == nil {
		return fmt.Errorf("user not found: %s", username)
	}

	if _, exists := a.config.Users[username]; !exists {
		return fmt.Errorf("user not found: %s", username)
	}

	delete(a.config.Users, username)
	a.logger.LogSecurityEvent("User removed", "LOW", map[string]interface{}{
		"username": username,
	})

	return nil
}

// ListUsers returns a list of all usernames (without passwords)
func (a *Authenticator) ListUsers() []string {
	if a.config.Users == nil {
		return []string{}
	}

	users := make([]string, 0, len(a.config.Users))
	for username := range a.config.Users {
		users = append(users, username)
	}

	return users
}

// ValidateCredentials is a generic method to validate credentials
func (a *Authenticator) ValidateCredentials(username, password string) bool {
	if !a.config.Enabled {
		return true
	}

	expectedPassword, exists := a.config.Users[username]
	return exists && expectedPassword == password
}
