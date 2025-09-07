package gui

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"smtp-gateway/internal/config"
	"smtp-gateway/internal/logging"
)

func TestNewGUIServer(t *testing.T) {
	cfg := config.DefaultConfig()
	logger, _ := logging.NewLogger(&cfg.Logging)

	gui := NewGUIServer(cfg, logger, 8080)

	if gui == nil {
		t.Error("Expected GUI server to be created")
	}

	if gui.config != cfg {
		t.Error("Expected config to be set")
	}

	if gui.logger != logger {
		t.Error("Expected logger to be set")
	}

	if gui.smtpStats == nil {
		t.Error("Expected stats to be initialized")
	}
}

func TestGUIServerRoutes(t *testing.T) {
	cfg := config.DefaultConfig()
	logger, _ := logging.NewLogger(&cfg.Logging)
	gui := NewGUIServer(cfg, logger, 8080)

	tests := []struct {
		path       string
		method     string
		expectCode int
	}{
		{"/", "GET", http.StatusOK},
		{"/dashboard", "GET", http.StatusOK},
		{"/config", "GET", http.StatusOK},
		{"/users", "GET", http.StatusOK},
		{"/logs", "GET", http.StatusOK},
		{"/api/stats", "GET", http.StatusOK},
		{"/api/config", "GET", http.StatusOK},
		{"/api/users", "GET", http.StatusOK},
		{"/static/style.css", "GET", http.StatusOK},
		{"/static/app.js", "GET", http.StatusOK},
	}

	for _, test := range tests {
		req := httptest.NewRequest(test.method, test.path, nil)
		w := httptest.NewRecorder()

		mux := http.NewServeMux()
		gui.setupRoutes(mux)
		mux.ServeHTTP(w, req)

		if w.Code != test.expectCode {
			t.Errorf("Expected status %d for %s %s, got %d", test.expectCode, test.method, test.path, w.Code)
		}
	}
}

func TestAPIStatsEndpoint(t *testing.T) {
	cfg := config.DefaultConfig()
	logger, _ := logging.NewLogger(&cfg.Logging)
	gui := NewGUIServer(cfg, logger, 8080)

	req := httptest.NewRequest("GET", "/api/stats", nil)
	w := httptest.NewRecorder()

	gui.handleAPIStats(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var stats SMTPStats
	if err := json.NewDecoder(w.Body).Decode(&stats); err != nil {
		t.Errorf("Failed to decode stats JSON: %v", err)
	}

	// Check if start time is recent
	if time.Since(stats.StartTime) > time.Minute {
		t.Error("Start time should be recent")
	}
}

func TestAPIConfigEndpoint(t *testing.T) {
	cfg := config.DefaultConfig()
	logger, _ := logging.NewLogger(&cfg.Logging)
	gui := NewGUIServer(cfg, logger, 8080)

	// Test GET
	req := httptest.NewRequest("GET", "/api/config", nil)
	w := httptest.NewRecorder()

	gui.handleAPIConfig(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var returnedConfig config.Config
	if err := json.NewDecoder(w.Body).Decode(&returnedConfig); err != nil {
		t.Errorf("Failed to decode config JSON: %v", err)
	}

	if returnedConfig.Server.Port != cfg.Server.Port {
		t.Error("Config not returned correctly")
	}
}

func TestAPIUsersEndpoint(t *testing.T) {
	cfg := config.DefaultConfig()
	logger, _ := logging.NewLogger(&cfg.Logging)
	gui := NewGUIServer(cfg, logger, 8080)

	// Test GET users
	req := httptest.NewRequest("GET", "/api/users", nil)
	w := httptest.NewRecorder()

	gui.handleAPIUsers(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var users map[string]string
	if err := json.NewDecoder(w.Body).Decode(&users); err != nil {
		t.Errorf("Failed to decode users JSON: %v", err)
	}

	// Test POST add user
	userReq := struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Action   string `json:"action"`
	}{
		Username: "testuser",
		Password: "testpass",
		Action:   "add",
	}

	reqBody, _ := json.Marshal(userReq)
	req = httptest.NewRequest("POST", "/api/users", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()

	gui.handleAPIUsers(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200 for add user, got %d", w.Code)
	}

	// Verify user was added
	if gui.config.Auth.Users["testuser"] != "testpass" {
		t.Error("User was not added correctly")
	}
}

func TestUpdateStats(t *testing.T) {
	cfg := config.DefaultConfig()
	logger, _ := logging.NewLogger(&cfg.Logging)
	gui := NewGUIServer(cfg, logger, 8080)

	initialConnections := gui.smtpStats.TotalConnections
	initialSessions := gui.smtpStats.ActiveSessions

	// Test connection opened
	gui.UpdateStats("connection_opened", nil)

	if gui.smtpStats.TotalConnections != initialConnections+1 {
		t.Error("Total connections should be incremented")
	}

	if gui.smtpStats.ActiveSessions != initialSessions+1 {
		t.Error("Active sessions should be incremented")
	}

	// Test connection closed
	gui.UpdateStats("connection_closed", nil)

	if gui.smtpStats.ActiveSessions != initialSessions {
		t.Error("Active sessions should be decremented")
	}

	// Test message received
	initialMessages := gui.smtpStats.TotalMessages
	gui.UpdateStats("message_received", nil)

	if gui.smtpStats.TotalMessages != initialMessages+1 {
		t.Error("Total messages should be incremented")
	}

	// Test auth success
	initialAuthSuccess := gui.smtpStats.AuthSuccesses
	gui.UpdateStats("auth_success", nil)

	if gui.smtpStats.AuthSuccesses != initialAuthSuccess+1 {
		t.Error("Auth successes should be incremented")
	}

	// Test auth failure
	initialAuthFailure := gui.smtpStats.AuthFailures
	gui.UpdateStats("auth_failure", nil)

	if gui.smtpStats.AuthFailures != initialAuthFailure+1 {
		t.Error("Auth failures should be incremented")
	}
}

func TestStaticFiles(t *testing.T) {
	cfg := config.DefaultConfig()
	logger, _ := logging.NewLogger(&cfg.Logging)
	gui := NewGUIServer(cfg, logger, 8080)

	tests := []struct {
		path        string
		contentType string
	}{
		{"/static/style.css", "text/css"},
		{"/static/app.js", "application/javascript"},
	}

	for _, test := range tests {
		req := httptest.NewRequest("GET", test.path, nil)
		w := httptest.NewRecorder()

		gui.handleStatic(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200 for %s, got %d", test.path, w.Code)
		}

		if w.Header().Get("Content-Type") != test.contentType {
			t.Errorf("Expected content type %s for %s, got %s", test.contentType, test.path, w.Header().Get("Content-Type"))
		}

		if len(w.Body.String()) == 0 {
			t.Errorf("Expected content for %s", test.path)
		}
	}
}

func TestAPITestEndpoint(t *testing.T) {
	cfg := config.DefaultConfig()
	logger, _ := logging.NewLogger(&cfg.Logging)
	gui := NewGUIServer(cfg, logger, 8080)

	req := httptest.NewRequest("POST", "/api/test", nil)
	w := httptest.NewRecorder()

	gui.handleAPITest(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Errorf("Failed to decode test result JSON: %v", err)
	}

	if result["status"] != "success" {
		t.Error("Expected test status to be success")
	}

	if result["message"] == "" {
		t.Error("Expected test message to be present")
	}
}

func TestAPIRestartEndpoint(t *testing.T) {
	cfg := config.DefaultConfig()
	logger, _ := logging.NewLogger(&cfg.Logging)
	gui := NewGUIServer(cfg, logger, 8080)

	req := httptest.NewRequest("POST", "/api/restart", nil)
	w := httptest.NewRecorder()

	gui.handleAPIRestart(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var result map[string]string
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Errorf("Failed to decode restart result JSON: %v", err)
	}

	if result["status"] != "success" {
		t.Error("Expected restart status to be success")
	}
}

func TestHTMLTemplateRendering(t *testing.T) {
	cfg := config.DefaultConfig()
	logger, _ := logging.NewLogger(&cfg.Logging)
	gui := NewGUIServer(cfg, logger, 8080)

	// Test dashboard template
	req := httptest.NewRequest("GET", "/dashboard", nil)
	w := httptest.NewRecorder()

	gui.handleDashboard(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200 for dashboard, got %d", w.Code)
	}

	if w.Header().Get("Content-Type") != "text/html" {
		t.Error("Expected Content-Type to be text/html")
	}

	body := w.Body.String()
	if !contains(body, "SMTP Gateway Management") {
		t.Error("Expected dashboard to contain title")
	}

	if !contains(body, "Server Status") {
		t.Error("Expected dashboard to contain server status")
	}
}

func TestGUIServerStartStop(t *testing.T) {
	cfg := config.DefaultConfig()
	logger, _ := logging.NewLogger(&cfg.Logging)
	gui := NewGUIServer(cfg, logger, 0) // Use port 0 for testing

	// Start the server
	err := gui.Start()
	if err != nil {
		t.Errorf("Failed to start GUI server: %v", err)
	}

	// Give the server a moment to start
	time.Sleep(100 * time.Millisecond)

	// Stop the server
	err = gui.Stop()
	if err != nil {
		t.Errorf("Failed to stop GUI server: %v", err)
	}
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || (len(s) > len(substr) && contains(s[1:], substr)) || (len(s) >= len(substr) && s[:len(substr)] == substr))
}

// Benchmark tests
func BenchmarkAPIStats(b *testing.B) {
	cfg := config.DefaultConfig()
	logger, _ := logging.NewLogger(&cfg.Logging)
	gui := NewGUIServer(cfg, logger, 8080)

	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("GET", "/api/stats", nil)
		w := httptest.NewRecorder()
		gui.handleAPIStats(w, req)
	}
}

func BenchmarkUpdateStats(b *testing.B) {
	cfg := config.DefaultConfig()
	logger, _ := logging.NewLogger(&cfg.Logging)
	gui := NewGUIServer(cfg, logger, 8080)

	for i := 0; i < b.N; i++ {
		gui.UpdateStats("connection_opened", nil)
	}
}
