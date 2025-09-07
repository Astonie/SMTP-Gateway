package ratelimit

import (
	"fmt"
	"net"
	"sync"
	"time"

	"smtp-gateway/internal/logging"
)

// RateLimiter manages rate limiting for SMTP connections
type RateLimiter struct {
	logger       *logging.Logger
	mu           sync.RWMutex
	ipLimits     map[string]*TokenBucket
	userLimits   map[string]*TokenBucket
	domainLimits map[string]*TokenBucket
	config       *RateLimitConfig
}

// RateLimitConfig holds rate limiting configuration
type RateLimitConfig struct {
	// Per-IP limits
	IPConnectionsPerMinute int `json:"ip_connections_per_minute"`
	IPMessagesPerHour      int `json:"ip_messages_per_hour"`

	// Per-user limits
	UserMessagesPerHour int `json:"user_messages_per_hour"`
	UserMessagesPerDay  int `json:"user_messages_per_day"`

	// Per-domain limits
	DomainMessagesPerHour int `json:"domain_messages_per_hour"`

	// Global limits
	GlobalConnectionsPerMinute int `json:"global_connections_per_minute"`
	GlobalMessagesPerHour      int `json:"global_messages_per_hour"`

	// Cleanup interval
	CleanupInterval time.Duration `json:"cleanup_interval"`
}

// TokenBucket implements token bucket rate limiting
type TokenBucket struct {
	capacity     int
	tokens       int
	refillRate   int // tokens per period
	refillPeriod time.Duration
	lastRefill   time.Time
	mu           sync.Mutex
}

// DefaultRateLimitConfig returns default rate limiting configuration
func DefaultRateLimitConfig() *RateLimitConfig {
	return &RateLimitConfig{
		IPConnectionsPerMinute:     60,
		IPMessagesPerHour:          100,
		UserMessagesPerHour:        500,
		UserMessagesPerDay:         2000,
		DomainMessagesPerHour:      1000,
		GlobalConnectionsPerMinute: 1000,
		GlobalMessagesPerHour:      10000,
		CleanupInterval:            time.Hour,
	}
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(config *RateLimitConfig, logger *logging.Logger) *RateLimiter {
	rl := &RateLimiter{
		logger:       logger,
		ipLimits:     make(map[string]*TokenBucket),
		userLimits:   make(map[string]*TokenBucket),
		domainLimits: make(map[string]*TokenBucket),
		config:       config,
	}

	// Start cleanup goroutine
	go rl.cleanupRoutine()

	return rl
}

// CheckConnectionLimit checks if a connection from the given IP is allowed
func (rl *RateLimiter) CheckConnectionLimit(clientIP string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	// Get or create bucket for this IP
	bucket := rl.getOrCreateIPBucket(clientIP, rl.config.IPConnectionsPerMinute, time.Minute)

	allowed := bucket.Allow(1)
	if !allowed {
		rl.logger.LogSecurityEvent("rate_limit_connection_blocked", "MEDIUM", map[string]interface{}{
			"client_ip": clientIP,
			"limit":     "ip_connections_per_minute",
		})
	}

	return allowed
}

// CheckMessageLimit checks if a message from the given user/IP/domain is allowed
func (rl *RateLimiter) CheckMessageLimit(clientIP, username, recipientDomain string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	// Check IP message limit
	ipBucket := rl.getOrCreateIPMessageBucket(clientIP)
	if !ipBucket.Allow(1) {
		rl.logger.LogSecurityEvent("rate_limit_message_blocked", "MEDIUM", map[string]interface{}{
			"client_ip": clientIP,
			"username":  username,
			"domain":    recipientDomain,
			"limit":     "ip_messages_per_hour",
		})
		return false
	}

	// Check user message limit if authenticated
	if username != "" {
		userBucket := rl.getOrCreateUserBucket(username)
		if !userBucket.Allow(1) {
			rl.logger.LogSecurityEvent("rate_limit_message_blocked", "MEDIUM", map[string]interface{}{
				"client_ip": clientIP,
				"username":  username,
				"domain":    recipientDomain,
				"limit":     "user_messages_per_hour",
			})
			return false
		}
	}

	// Check domain message limit
	if recipientDomain != "" {
		domainBucket := rl.getOrCreateDomainBucket(recipientDomain)
		if !domainBucket.Allow(1) {
			rl.logger.LogSecurityEvent("rate_limit_message_blocked", "MEDIUM", map[string]interface{}{
				"client_ip": clientIP,
				"username":  username,
				"domain":    recipientDomain,
				"limit":     "domain_messages_per_hour",
			})
			return false
		}
	}

	return true
}

// getOrCreateIPBucket gets or creates a token bucket for IP connections
func (rl *RateLimiter) getOrCreateIPBucket(ip string, capacity int, period time.Duration) *TokenBucket {
	key := fmt.Sprintf("conn_%s", ip)
	if bucket, exists := rl.ipLimits[key]; exists {
		return bucket
	}

	bucket := NewTokenBucket(capacity, capacity, period)
	rl.ipLimits[key] = bucket
	return bucket
}

// getOrCreateIPMessageBucket gets or creates a token bucket for IP messages
func (rl *RateLimiter) getOrCreateIPMessageBucket(ip string) *TokenBucket {
	key := fmt.Sprintf("msg_%s", ip)
	if bucket, exists := rl.ipLimits[key]; exists {
		return bucket
	}

	bucket := NewTokenBucket(rl.config.IPMessagesPerHour, rl.config.IPMessagesPerHour, time.Hour)
	rl.ipLimits[key] = bucket
	return bucket
}

// getOrCreateUserBucket gets or creates a token bucket for user messages
func (rl *RateLimiter) getOrCreateUserBucket(username string) *TokenBucket {
	if bucket, exists := rl.userLimits[username]; exists {
		return bucket
	}

	bucket := NewTokenBucket(rl.config.UserMessagesPerHour, rl.config.UserMessagesPerHour, time.Hour)
	rl.userLimits[username] = bucket
	return bucket
}

// getOrCreateDomainBucket gets or creates a token bucket for domain messages
func (rl *RateLimiter) getOrCreateDomainBucket(domain string) *TokenBucket {
	if bucket, exists := rl.domainLimits[domain]; exists {
		return bucket
	}

	bucket := NewTokenBucket(rl.config.DomainMessagesPerHour, rl.config.DomainMessagesPerHour, time.Hour)
	rl.domainLimits[domain] = bucket
	return bucket
}

// cleanupRoutine periodically cleans up old buckets
func (rl *RateLimiter) cleanupRoutine() {
	ticker := time.NewTicker(rl.config.CleanupInterval)
	defer ticker.Stop()

	for range ticker.C {
		rl.cleanup()
	}
}

// cleanup removes old and inactive buckets
func (rl *RateLimiter) cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-2 * rl.config.CleanupInterval)

	// Cleanup IP limits
	for key, bucket := range rl.ipLimits {
		bucket.mu.Lock()
		if bucket.lastRefill.Before(cutoff) {
			delete(rl.ipLimits, key)
		}
		bucket.mu.Unlock()
	}

	// Cleanup user limits
	for key, bucket := range rl.userLimits {
		bucket.mu.Lock()
		if bucket.lastRefill.Before(cutoff) {
			delete(rl.userLimits, key)
		}
		bucket.mu.Unlock()
	}

	// Cleanup domain limits
	for key, bucket := range rl.domainLimits {
		bucket.mu.Lock()
		if bucket.lastRefill.Before(cutoff) {
			delete(rl.domainLimits, key)
		}
		bucket.mu.Unlock()
	}
}

// GetStats returns rate limiting statistics
func (rl *RateLimiter) GetStats() map[string]interface{} {
	rl.mu.RLock()
	defer rl.mu.RUnlock()

	return map[string]interface{}{
		"ip_buckets":     len(rl.ipLimits),
		"user_buckets":   len(rl.userLimits),
		"domain_buckets": len(rl.domainLimits),
		"config":         rl.config,
	}
}

// NewTokenBucket creates a new token bucket
func NewTokenBucket(capacity, initial int, refillPeriod time.Duration) *TokenBucket {
	return &TokenBucket{
		capacity:     capacity,
		tokens:       initial,
		refillRate:   capacity,
		refillPeriod: refillPeriod,
		lastRefill:   time.Now(),
	}
}

// Allow checks if n tokens can be consumed
func (tb *TokenBucket) Allow(n int) bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	tb.refill()

	if tb.tokens >= n {
		tb.tokens -= n
		return true
	}

	return false
}

// refill adds tokens to the bucket based on elapsed time
func (tb *TokenBucket) refill() {
	now := time.Now()
	elapsed := now.Sub(tb.lastRefill)

	if elapsed >= tb.refillPeriod {
		periods := int(elapsed / tb.refillPeriod)
		tokensToAdd := periods * tb.refillRate

		tb.tokens += tokensToAdd
		if tb.tokens > tb.capacity {
			tb.tokens = tb.capacity
		}

		tb.lastRefill = now
	}
}

// ExtractIP extracts IP address from connection
func ExtractIP(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	return host
}
