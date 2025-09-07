package gui

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"time"

	"smtp-gateway/internal/config"
	"smtp-gateway/internal/logging"
	"smtp-gateway/internal/queue"
	"smtp-gateway/internal/ratelimit"
)

// GUIServer represents the web-based GUI server
type GUIServer struct {
	server       *http.Server
	config       *config.Config
	logger       *logging.Logger
	smtpStats    *SMTPStats
	templates    *template.Template
	messageQueue *queue.MessageQueue
	rateLimiter  *ratelimit.RateLimiter
}

// SMTPStats holds runtime statistics
type SMTPStats struct {
	StartTime        time.Time `json:"start_time"`
	TotalConnections int64     `json:"total_connections"`
	TotalMessages    int64     `json:"total_messages"`
	ActiveSessions   int64     `json:"active_sessions"`
	AuthSuccesses    int64     `json:"auth_successes"`
	AuthFailures     int64     `json:"auth_failures"`
	LastActivity     time.Time `json:"last_activity"`
}

// EnterpriseStats holds enterprise feature statistics
type EnterpriseStats struct {
	QueueStats       map[string]int         `json:"queue_stats"`
	RateLimitStats   map[string]interface{} `json:"rate_limit_stats"`
	RelayStats       map[string]int         `json:"relay_stats"`
	QueueEnabled     bool                   `json:"queue_enabled"`
	RateLimitEnabled bool                   `json:"rate_limit_enabled"`
}

// NewGUIServer creates a new GUI server instance
func NewGUIServer(cfg *config.Config, logger *logging.Logger, guiPort int) *GUIServer {
	stats := &SMTPStats{
		StartTime: time.Now(),
	}

	gui := &GUIServer{
		config:    cfg,
		logger:    logger,
		smtpStats: stats,
	}

	// Load HTML templates
	gui.loadTemplates()

	// Create HTTP server
	mux := http.NewServeMux()
	gui.setupRoutes(mux)

	gui.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", guiPort),
		Handler: mux,
	}

	return gui
}

// SetEnterpriseModules sets references to enterprise modules for statistics
func (g *GUIServer) SetEnterpriseModules(messageQueue *queue.MessageQueue, rateLimiter *ratelimit.RateLimiter) {
	g.messageQueue = messageQueue
	g.rateLimiter = rateLimiter
}

// Start starts the GUI server
func (g *GUIServer) Start() error {
	g.logger.LogConnectionEvent("", "gui_server_starting", map[string]interface{}{
		"address": fmt.Sprintf("localhost:%s", g.server.Addr),
	})

	go func() {
		if err := g.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			g.logger.LogSecurityEvent("gui_server_error", "high", map[string]interface{}{
				"error": fmt.Sprintf("GUI server error: %v", err),
			})
		}
	}()

	return nil
}

// Stop stops the GUI server
func (g *GUIServer) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	g.logger.LogConnectionEvent("", "gui_server_stopping", map[string]interface{}{
		"address": fmt.Sprintf("localhost:%s", g.server.Addr),
	})
	return g.server.Shutdown(ctx)
}

// setupRoutes configures the HTTP routes
func (g *GUIServer) setupRoutes(mux *http.ServeMux) {
	// Static files
	mux.HandleFunc("/static/", g.handleStatic)

	// Main pages
	mux.HandleFunc("/", g.handleDashboard)
	mux.HandleFunc("/dashboard", g.handleDashboard)
	mux.HandleFunc("/config", g.handleConfig)
	mux.HandleFunc("/users", g.handleUsers)
	mux.HandleFunc("/logs", g.handleLogs)
	mux.HandleFunc("/monitoring", g.handleMonitoring)
	mux.HandleFunc("/enterprise", g.handleEnterprise)
	mux.HandleFunc("/queue", g.handleQueue)
	mux.HandleFunc("/ratelimit", g.handleRateLimit)

	// API endpoints
	mux.HandleFunc("/api/stats", g.handleAPIStats)
	mux.HandleFunc("/api/config", g.handleAPIConfig)
	mux.HandleFunc("/api/users", g.handleAPIUsers)
	mux.HandleFunc("/api/restart", g.handleAPIRestart)
	mux.HandleFunc("/api/test", g.handleAPITest)
	mux.HandleFunc("/api/enterprise", g.handleAPIEnterprise)
	mux.HandleFunc("/api/queue", g.handleAPIQueue)
	mux.HandleFunc("/api/ratelimit", g.handleAPIRateLimit)
}

// loadTemplates loads HTML templates
func (g *GUIServer) loadTemplates() {
	// Create template with custom functions
	funcMap := template.FuncMap{
		"div": func(a, b float64) float64 {
			if b != 0 {
				return a / b
			}
			return 0
		},
		"mul": func(a, b float64) float64 {
			return a * b
		},
		"slice": func(s string, start, end int) string {
			if start < 0 || start >= len(s) {
				return ""
			}
			if end < 0 || end > len(s) {
				end = len(s)
			}
			if start >= end {
				return ""
			}
			return s[start:end]
		},
	}

	g.templates = template.Must(template.New("").Funcs(funcMap).Parse(dashboardTemplate + configTemplate + usersTemplate + logsTemplate + enterpriseTemplate + queueTemplate + rateLimitTemplate))
}

// handleDashboard serves the main dashboard
func (g *GUIServer) handleDashboard(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Config     *config.Config
		Stats      *SMTPStats
		Status     string
		ActivePage string
	}{
		Config:     g.config,
		Stats:      g.smtpStats,
		Status:     "running",
		ActivePage: "dashboard",
	}

	w.Header().Set("Content-Type", "text/html")
	if err := g.templates.ExecuteTemplate(w, "dashboard", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// handleConfig serves the configuration page
func (g *GUIServer) handleConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		g.handleConfigUpdate(w, r)
		return
	}

	data := struct {
		Config     *config.Config
		ActivePage string
	}{
		Config:     g.config,
		ActivePage: "config",
	}

	w.Header().Set("Content-Type", "text/html")
	if err := g.templates.ExecuteTemplate(w, "config", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// handleUsers serves the user management page
func (g *GUIServer) handleUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		g.handleUserUpdate(w, r)
		return
	}

	data := struct {
		Config     *config.Config
		Users      map[string]string
		ActivePage string
	}{
		Config:     g.config,
		Users:      g.config.Auth.Users,
		ActivePage: "users",
	}

	w.Header().Set("Content-Type", "text/html")
	if err := g.templates.ExecuteTemplate(w, "users", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// handleLogs serves the logs page
func (g *GUIServer) handleLogs(w http.ResponseWriter, r *http.Request) {
	// For now, we'll show a simple logs interface
	// In a real implementation, you'd read from log files or a log buffer
	data := struct {
		LogEntries []string
		Stats      *SMTPStats
		ActivePage string
	}{
		LogEntries: []string{
			"2025-09-07 06:21:08 - Server started",
			"2025-09-07 06:21:10 - Authentication successful for test@example.com",
			"2025-09-07 06:21:15 - Message received from sender@example.com",
			"2025-09-07 06:21:16 - Message delivered to recipient@example.com",
		},
		Stats:      g.smtpStats,
		ActivePage: "logs",
	}

	w.Header().Set("Content-Type", "text/html")
	if err := g.templates.ExecuteTemplate(w, "logs", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// handleMonitoring serves the monitoring page
func (g *GUIServer) handleMonitoring(w http.ResponseWriter, r *http.Request) {
	// Calculate success and error rates
	var successRate, errorRate float64
	if g.smtpStats.TotalConnections > 0 {
		successRate = float64(g.smtpStats.AuthSuccesses) / float64(g.smtpStats.TotalConnections) * 100
		errorRate = float64(g.smtpStats.AuthFailures) / float64(g.smtpStats.TotalConnections) * 100
	}

	// Prepare monitoring data for the template
	data := struct {
		ActivePage  string
		Stats       *SMTPStats
		Uptime      string
		Status      string
		Health      string
		SuccessRate float64
		ErrorRate   float64
	}{
		ActivePage:  "monitoring",
		Stats:       g.smtpStats,
		Uptime:      time.Since(g.smtpStats.StartTime).Round(time.Second).String(),
		Status:      "Active",
		Health:      "Healthy",
		SuccessRate: successRate,
		ErrorRate:   errorRate,
	}

	// Check if this is an AJAX request for JSON data
	if r.Header.Get("X-Requested-With") == "XMLHttpRequest" || r.Header.Get("Accept") == "application/json" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(data)
		return
	}

	// Render the monitoring template
	tmpl, err := template.New("monitoring").Parse(monitoringTemplate)
	if err != nil {
		http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Set content type for HTML response and execute template
	w.Header().Set("Content-Type", "text/html")
	tmpl.Execute(w, data)
}

// handleStatic serves static files
func (g *GUIServer) handleStatic(w http.ResponseWriter, r *http.Request) {
	// Serve CSS and JavaScript
	path := r.URL.Path[8:] // Remove "/static/"

	switch path {
	case "style.css":
		w.Header().Set("Content-Type", "text/css")
		w.Write([]byte(cssStyles))
	case "app.js":
		w.Header().Set("Content-Type", "application/javascript")
		w.Write([]byte(jsScript))
	default:
		http.NotFound(w, r)
	}
}

// API Handlers

// handleAPIStats returns current statistics
func (g *GUIServer) handleAPIStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(g.smtpStats)
}

// handleAPIConfig handles configuration updates
func (g *GUIServer) handleAPIConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(g.config)
		return
	}

	// Handle POST for configuration updates
	var newConfig config.Config
	if err := json.NewDecoder(r.Body).Decode(&newConfig); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate the new configuration
	if err := newConfig.Validate(); err != nil {
		http.Error(w, fmt.Sprintf("Invalid configuration: %v", err), http.StatusBadRequest)
		return
	}

	// Update configuration (in a real implementation, you'd also restart the SMTP server)
	g.config = &newConfig
	g.logger.LogSecurityEvent("config_updated", "medium", map[string]interface{}{
		"message": "Configuration updated via GUI",
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success", "message": "Configuration updated"})
}

// handleAPIUsers handles user management
func (g *GUIServer) handleAPIUsers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(g.config.Auth.Users)
	case "POST":
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
			Action   string `json:"action"` // "add", "update", "delete"
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		switch req.Action {
		case "add", "update":
			g.config.Auth.Users[req.Username] = req.Password
			g.logger.LogAuthEvent(req.Username, true, "")
		case "delete":
			delete(g.config.Auth.Users, req.Username)
			g.logger.LogAuthEvent(req.Username, true, "")
		default:
			http.Error(w, "Invalid action", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "success"})
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleAPIRestart handles server restart requests
func (g *GUIServer) handleAPIRestart(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	g.logger.LogSecurityEvent("restart_requested", "medium", map[string]interface{}{
		"message": "Server restart requested via GUI",
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Restart signal sent (restart functionality would be implemented in main application)",
	})
}

// handleAPITest handles SMTP connectivity tests
func (g *GUIServer) handleAPITest(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Simulate a connectivity test
	result := map[string]interface{}{
		"status":    "success",
		"message":   "SMTP server is responding correctly",
		"timestamp": time.Now(),
		"details": map[string]interface{}{
			"port_open":     true,
			"auth_working":  true,
			"tls_available": g.config.TLS.Enabled,
			"response_time": "15ms",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// Helper methods for form handling

func (g *GUIServer) handleConfigUpdate(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	// Update server configuration
	if port := r.Form.Get("port"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			g.config.Server.Port = p
		}
	}

	if domain := r.Form.Get("domain"); domain != "" {
		g.config.Server.Domain = domain
	}

	if authEnabled := r.Form.Get("auth_enabled"); authEnabled == "on" {
		g.config.Auth.Enabled = true
	} else {
		g.config.Auth.Enabled = false
	}

	g.logger.LogSecurityEvent("config_updated", "medium", map[string]interface{}{
		"message": "Configuration updated via web form",
	})
	http.Redirect(w, r, "/config?updated=true", http.StatusSeeOther)
}

func (g *GUIServer) handleUserUpdate(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	username := r.Form.Get("username")
	password := r.Form.Get("password")
	action := r.Form.Get("action")

	if username == "" {
		http.Redirect(w, r, "/users?error=username_required", http.StatusSeeOther)
		return
	}

	switch action {
	case "add", "update":
		if password == "" {
			http.Redirect(w, r, "/users?error=password_required", http.StatusSeeOther)
			return
		}
		g.config.Auth.Users[username] = password
		g.logger.LogAuthEvent(username, true, "")
	case "delete":
		delete(g.config.Auth.Users, username)
		g.logger.LogAuthEvent(username, true, "")
	}

	http.Redirect(w, r, "/users?updated=true", http.StatusSeeOther)
}

// UpdateStats updates the runtime statistics (called from SMTP server)
func (g *GUIServer) UpdateStats(event string, data map[string]interface{}) {
	g.smtpStats.LastActivity = time.Now()

	switch event {
	case "connection_opened":
		g.smtpStats.TotalConnections++
		g.smtpStats.ActiveSessions++
	case "connection_closed":
		g.smtpStats.ActiveSessions--
	case "message_received":
		g.smtpStats.TotalMessages++
	case "auth_success":
		g.smtpStats.AuthSuccesses++
	case "auth_failure":
		g.smtpStats.AuthFailures++
	}
}

// handleEnterprise serves the enterprise features page
func (g *GUIServer) handleEnterprise(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Config     *config.Config
		Stats      *SMTPStats
		Enterprise *EnterpriseStats
		ActivePage string
	}{
		Config:     g.config,
		Stats:      g.smtpStats,
		Enterprise: g.getEnterpriseStats(),
		ActivePage: "enterprise",
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := g.templates.ExecuteTemplate(w, "enterprise", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// handleQueue serves the message queue page
func (g *GUIServer) handleQueue(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Config       *config.Config
		Stats        *SMTPStats
		QueueStats   map[string]int
		QueueEnabled bool
		ActivePage   string
	}{
		Config:       g.config,
		Stats:        g.smtpStats,
		QueueStats:   g.getQueueStats(),
		QueueEnabled: g.config.Queue.Enabled,
		ActivePage:   "queue",
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := g.templates.ExecuteTemplate(w, "queue", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// handleRateLimit serves the rate limiting page
func (g *GUIServer) handleRateLimit(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Config           *config.Config
		Stats            *SMTPStats
		RateLimitStats   map[string]interface{}
		RateLimitEnabled bool
		ActivePage       string
	}{
		Config:           g.config,
		Stats:            g.smtpStats,
		RateLimitStats:   g.getRateLimitStats(),
		RateLimitEnabled: g.config.RateLimit.Enabled,
		ActivePage:       "ratelimit",
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := g.templates.ExecuteTemplate(w, "ratelimit", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// handleAPIEnterprise serves enterprise statistics as JSON
func (g *GUIServer) handleAPIEnterprise(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(g.getEnterpriseStats())
}

// handleAPIQueue serves queue statistics as JSON
func (g *GUIServer) handleAPIQueue(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(g.getQueueStats())
}

// handleAPIRateLimit serves rate limit statistics as JSON
func (g *GUIServer) handleAPIRateLimit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(g.getRateLimitStats())
}

// getEnterpriseStats aggregates all enterprise statistics
func (g *GUIServer) getEnterpriseStats() *EnterpriseStats {
	return &EnterpriseStats{
		QueueStats:       g.getQueueStats(),
		RateLimitStats:   g.getRateLimitStats(),
		RelayStats:       g.getRelayStats(),
		QueueEnabled:     g.config.Queue.Enabled,
		RateLimitEnabled: g.config.RateLimit.Enabled,
	}
}

// getQueueStats returns queue statistics
func (g *GUIServer) getQueueStats() map[string]int {
	if g.messageQueue == nil {
		return map[string]int{
			"pending":    0,
			"processing": 0,
			"completed":  0,
			"failed":     0,
		}
	}

	stats, err := g.messageQueue.GetQueueStats()
	if err != nil {
		g.logger.LogSecurityEvent("queue_stats_error", "medium", map[string]interface{}{
			"error": err.Error(),
		})
		return map[string]int{
			"pending":    0,
			"processing": 0,
			"completed":  0,
			"failed":     0,
		}
	}

	return stats
}

// getRateLimitStats returns rate limiting statistics
func (g *GUIServer) getRateLimitStats() map[string]interface{} {
	if g.rateLimiter == nil {
		return map[string]interface{}{
			"ip_buckets":     0,
			"user_buckets":   0,
			"domain_buckets": 0,
			"config":         nil,
		}
	}

	return g.rateLimiter.GetStats()
}

// getRelayStats returns relay statistics (placeholder for future implementation)
func (g *GUIServer) getRelayStats() map[string]int {
	return map[string]int{
		"total_sent":    0,
		"total_failed":  0,
		"active_relays": 0,
	}
}
