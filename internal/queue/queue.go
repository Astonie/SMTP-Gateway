package queue

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"smtp-gateway/internal/logging"
	"smtp-gateway/internal/relay"
)

// MessageQueue manages email message queueing and retry logic
type MessageQueue struct {
	queueDir   string
	logger     *logging.Logger
	mu         sync.RWMutex
	maxRetries int
	retryDelay time.Duration
	maxDelay   time.Duration
	running    bool
	stopChan   chan struct{}
	wg         sync.WaitGroup
}

// QueuedMessage represents a message in the queue
type QueuedMessage struct {
	ID        string         `json:"id"`
	Message   *relay.Message `json:"message"`
	RelayHost string         `json:"relay_host"`
	Status    string         `json:"status"` // pending, processing, failed, completed
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	Attempts  int            `json:"attempts"`
	LastError string         `json:"last_error"`
	NextRetry time.Time      `json:"next_retry"`
}

// QueueConfig holds queue configuration
type QueueConfig struct {
	QueueDir          string        `json:"queue_dir"`
	MaxRetries        int           `json:"max_retries"`
	RetryDelay        time.Duration `json:"retry_delay"`
	MaxDelay          time.Duration `json:"max_delay"`
	ProcessorInterval time.Duration `json:"processor_interval"`
}

// DefaultQueueConfig returns default queue configuration
func DefaultQueueConfig() *QueueConfig {
	return &QueueConfig{
		QueueDir:          "./queue",
		MaxRetries:        5,
		RetryDelay:        time.Minute,
		MaxDelay:          time.Hour,
		ProcessorInterval: 30 * time.Second,
	}
}

// NewMessageQueue creates a new message queue
func NewMessageQueue(config *QueueConfig, logger *logging.Logger) (*MessageQueue, error) {
	// Create queue directory if it doesn't exist
	if err := os.MkdirAll(config.QueueDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create queue directory: %w", err)
	}

	return &MessageQueue{
		queueDir:   config.QueueDir,
		logger:     logger,
		maxRetries: config.MaxRetries,
		retryDelay: config.RetryDelay,
		maxDelay:   config.MaxDelay,
		stopChan:   make(chan struct{}),
	}, nil
}

// Enqueue adds a message to the queue
func (q *MessageQueue) Enqueue(message *relay.Message, relayHost string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	queuedMsg := &QueuedMessage{
		ID:        generateQueueID(),
		Message:   message,
		RelayHost: relayHost,
		Status:    "pending",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Attempts:  0,
		NextRetry: time.Now(),
	}

	if err := q.saveMessage(queuedMsg); err != nil {
		return fmt.Errorf("failed to save message to queue: %w", err)
	}

	q.logger.LogEmailEvent(message.MessageID, message.From, message.Recipients, "message_queued")
	return nil
}

// Start starts the queue processor
func (q *MessageQueue) Start() {
	q.mu.Lock()
	if q.running {
		q.mu.Unlock()
		return
	}
	q.running = true
	q.mu.Unlock()

	q.wg.Add(1)
	go q.processor()
	q.logger.LogSystemEvent("queue_processor_started", nil)
}

// Stop stops the queue processor
func (q *MessageQueue) Stop() {
	q.mu.Lock()
	if !q.running {
		q.mu.Unlock()
		return
	}
	q.running = false
	q.mu.Unlock()

	close(q.stopChan)
	q.wg.Wait()
	q.logger.LogSystemEvent("queue_processor_stopped", nil)
}

// processor runs the queue processing loop
func (q *MessageQueue) processor() {
	defer q.wg.Done()

	ticker := time.NewTicker(30 * time.Second) // Process every 30 seconds
	defer ticker.Stop()

	for {
		select {
		case <-q.stopChan:
			return
		case <-ticker.C:
			q.processQueue()
		}
	}
}

// processQueue processes pending messages in the queue
func (q *MessageQueue) processQueue() {
	q.mu.Lock()
	defer q.mu.Unlock()

	messages, err := q.loadPendingMessages()
	if err != nil {
		q.logger.LogSystemEvent("queue_load_error", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	for _, queuedMsg := range messages {
		// Check if it's time to retry
		if time.Now().Before(queuedMsg.NextRetry) {
			continue
		}

		// Check if max retries exceeded
		if queuedMsg.Attempts >= q.maxRetries {
			queuedMsg.Status = "failed"
			queuedMsg.UpdatedAt = time.Now()
			q.saveMessage(queuedMsg)
			q.logger.LogEmailEvent(queuedMsg.Message.MessageID, queuedMsg.Message.From,
				queuedMsg.Message.Recipients, "message_max_retries_exceeded")
			continue
		}

		// Process message
		q.processMessage(queuedMsg)
	}
}

// processMessage processes a single queued message
func (q *MessageQueue) processMessage(queuedMsg *QueuedMessage) {
	queuedMsg.Status = "processing"
	queuedMsg.Attempts++
	queuedMsg.UpdatedAt = time.Now()

	// Parse relay configuration
	relayClient := relay.NewRelayClient(nil, q.logger)
	relayConfig, err := relayClient.ParseRelayHost(queuedMsg.RelayHost)
	if err != nil {
		queuedMsg.Status = "failed"
		queuedMsg.LastError = err.Error()
		q.saveMessage(queuedMsg)
		return
	}

	// Attempt to send message
	err = relayClient.SendMessage(queuedMsg.Message, relayConfig)
	if err != nil {
		// Determine if error is temporary or permanent
		if q.isTemporaryError(err) {
			// Schedule retry with exponential backoff
			queuedMsg.Status = "pending"
			queuedMsg.LastError = err.Error()
			queuedMsg.NextRetry = q.calculateNextRetry(queuedMsg.Attempts)
		} else {
			// Permanent error - mark as failed
			queuedMsg.Status = "failed"
			queuedMsg.LastError = err.Error()
		}
	} else {
		// Success - mark as completed
		queuedMsg.Status = "completed"
		queuedMsg.LastError = ""
	}

	queuedMsg.UpdatedAt = time.Now()
	q.saveMessage(queuedMsg)
}

// isTemporaryError determines if an error is temporary (should retry)
func (q *MessageQueue) isTemporaryError(err error) bool {
	errStr := err.Error()

	// Common temporary SMTP errors (4xx codes)
	temporaryErrors := []string{
		"450", "451", "452", "453", // Mailbox temporarily unavailable
		"421", // Service not available
		"connection refused",
		"timeout",
		"network",
		"temporary failure",
	}

	for _, tempErr := range temporaryErrors {
		if contains(errStr, tempErr) {
			return true
		}
	}

	return false
}

// calculateNextRetry calculates next retry time with exponential backoff
func (q *MessageQueue) calculateNextRetry(attempts int) time.Time {
	delay := q.retryDelay * time.Duration(1<<uint(attempts-1)) // 2^(attempts-1)
	if delay > q.maxDelay {
		delay = q.maxDelay
	}
	return time.Now().Add(delay)
}

// saveMessage saves a queued message to disk
func (q *MessageQueue) saveMessage(msg *QueuedMessage) error {
	data, err := json.MarshalIndent(msg, "", "  ")
	if err != nil {
		return err
	}

	filename := fmt.Sprintf("%s_%s.json", msg.Status, msg.ID)
	filepath := filepath.Join(q.queueDir, filename)

	return ioutil.WriteFile(filepath, data, 0644)
}

// loadPendingMessages loads all pending messages from disk
func (q *MessageQueue) loadPendingMessages() ([]*QueuedMessage, error) {
	files, err := ioutil.ReadDir(q.queueDir)
	if err != nil {
		return nil, err
	}

	var messages []*QueuedMessage
	for _, file := range files {
		if !file.IsDir() && (filepath.Ext(file.Name()) == ".json") {
			// Only load pending messages
			if !contains(file.Name(), "pending_") {
				continue
			}

			msg, err := q.loadMessage(filepath.Join(q.queueDir, file.Name()))
			if err != nil {
				q.logger.LogSystemEvent("queue_message_load_error", map[string]interface{}{
					"file":  file.Name(),
					"error": err.Error(),
				})
				continue
			}
			messages = append(messages, msg)
		}
	}

	// Sort by next retry time
	sort.Slice(messages, func(i, j int) bool {
		return messages[i].NextRetry.Before(messages[j].NextRetry)
	})

	return messages, nil
}

// loadMessage loads a single message from disk
func (q *MessageQueue) loadMessage(filepath string) (*QueuedMessage, error) {
	data, err := ioutil.ReadFile(filepath)
	if err != nil {
		return nil, err
	}

	var msg QueuedMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, err
	}

	return &msg, nil
}

// GetQueueStats returns queue statistics
func (q *MessageQueue) GetQueueStats() (map[string]int, error) {
	q.mu.RLock()
	defer q.mu.RUnlock()

	files, err := ioutil.ReadDir(q.queueDir)
	if err != nil {
		return nil, err
	}

	stats := map[string]int{
		"pending":    0,
		"processing": 0,
		"completed":  0,
		"failed":     0,
	}

	for _, file := range files {
		if !file.IsDir() && filepath.Ext(file.Name()) == ".json" {
			for status := range stats {
				if contains(file.Name(), status+"_") {
					stats[status]++
					break
				}
			}
		}
	}

	return stats, nil
}

// generateQueueID generates a unique queue ID
func generateQueueID() string {
	return fmt.Sprintf("%d_%d", time.Now().UnixNano(), os.Getpid())
}

// contains checks if string contains substring
func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}
