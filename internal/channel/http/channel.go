// Package http provides an HTTP-based message channel.
package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/cornjosh/helloclaw/internal/channel"
)

// Channel implements an HTTP-based message channel.
type Channel struct {
	name    string
	handler channel.MessageHandler
	server  *http.Server
	addr    string
	mu      sync.RWMutex
	running bool
}

// Config holds the HTTP channel configuration.
type Config struct {
	// Addr is the address to listen on (e.g., ":8080").
	Addr string
}

// NewChannel creates a new HTTP channel.
func NewChannel(cfg *Config) *Channel {
	if cfg == nil {
		cfg = &Config{Addr: ":8080"}
	}
	return &Channel{
		name: "http",
		addr: cfg.Addr,
	}
}

// Name returns the channel name.
func (c *Channel) Name() string {
	return c.name
}

// Start starts the HTTP server.
func (c *Channel) Start(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	mux := http.NewServeMux()
	mux.HandleFunc("/chat", c.handleChat)
	mux.HandleFunc("/health", c.handleHealth)

	c.server = &http.Server{
		Addr:    c.addr,
		Handler: mux,
	}

	c.running = true

	// Start server in goroutine
	go func() {
		if err := c.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("HTTP server error: %v\n", err)
		}
	}()

	return nil
}

// Stop stops the HTTP server.
func (c *Channel) Stop(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.running = false
	if c.server != nil {
		return c.server.Shutdown(ctx)
	}
	return nil
}

// SetHandler sets the message handler.
func (c *Channel) SetHandler(handler channel.MessageHandler) {
	c.handler = handler
}

// handleChat handles chat requests.
func (c *Channel) handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request
	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Create message
	msg := &channel.Message{
		ID:        uuid.New().String(),
		Content:   req.Message,
		ChannelID: c.name,
	}

	// Process with handler
	c.mu.RLock()
	handler := c.handler
	c.mu.RUnlock()

	if handler == nil {
		http.Error(w, "Handler not configured", http.StatusInternalServerError)
		return
	}

	response, err := handler(r.Context(), msg)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error: %v", err), http.StatusInternalServerError)
		return
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ChatResponse{
		ID:      msg.ID,
		Message: response.Content,
	})
}

// handleHealth handles health check requests.
func (c *Channel) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(HealthResponse{
		Status:    "ok",
		Timestamp: time.Now().Format(time.RFC3339),
	})
}

// IsRunning returns whether the channel is running.
func (c *Channel) IsRunning() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.running
}

// ChatRequest represents a chat request.
type ChatRequest struct {
	Message string `json:"message"`
}

// ChatResponse represents a chat response.
type ChatResponse struct {
	ID      string `json:"id"`
	Message string `json:"message"`
}

// HealthResponse represents a health check response.
type HealthResponse struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
}
