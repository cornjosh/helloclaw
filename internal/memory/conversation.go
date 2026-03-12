// Package memory provides memory management for conversations.
package memory

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
)

// Conversation represents a conversation session.
type Conversation struct {
	ID        string            `json:"id"`
	Messages  []*schema.Message `json:"messages"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`

	// Internal fields
	filePath      string
	maxWindowSize int
	mu            sync.RWMutex
}

// NewConversation creates a new conversation.
func NewConversation(id string, filePath string, maxWindowSize int) *Conversation {
	if id == "" {
		id = uuid.New().String()
	}
	if maxWindowSize <= 0 {
		maxWindowSize = 50 // default window size
	}

	return &Conversation{
		ID:            id,
		Messages:      make([]*schema.Message, 0),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
		filePath:      filePath,
		maxWindowSize: maxWindowSize,
	}
}

// LoadConversation loads a conversation from a JSONL file.
func LoadConversation(filePath string, maxWindowSize int) (*Conversation, error) {
	// Get conversation ID from filename
	id := strings.TrimSuffix(filepath.Base(filePath), ".jsonl")

	conv := NewConversation(id, filePath, maxWindowSize)

	// Read existing messages
	file, err := os.Open(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return conv, nil // Return empty conversation if file doesn't exist
		}
		return nil, fmt.Errorf("failed to open conversation file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var msg schema.Message
		if err := json.Unmarshal(scanner.Bytes(), &msg); err != nil {
			// Skip malformed lines
			continue
		}
		conv.Messages = append(conv.Messages, &msg)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read conversation file: %w", err)
	}

	return conv, nil
}

// Append adds a message to the conversation.
func (c *Conversation) Append(msg *schema.Message) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.Messages = append(c.Messages, msg)
	c.UpdatedAt = time.Now()

	// Save incrementally
	return c.saveMessage(msg)
}

// saveMessage saves a single message to the JSONL file.
func (c *Conversation) saveMessage(msg *schema.Message) error {
	// Ensure directory exists
	dir := filepath.Dir(c.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create conversation directory: %w", err)
	}

	// Open file for appending
	file, err := os.OpenFile(c.filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open conversation file: %w", err)
	}
	defer file.Close()

	// Write message as JSON line
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	if _, err := file.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	return nil
}

// GetMessages returns messages within the window size.
func (c *Conversation) GetMessages() []*schema.Message {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if len(c.Messages) <= c.maxWindowSize {
		return c.Messages
	}

	// Return the most recent messages within window
	return c.Messages[len(c.Messages)-c.maxWindowSize:]
}

// GetAllMessages returns all messages.
func (c *Conversation) GetAllMessages() []*schema.Message {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Messages
}

// Clear removes all messages from memory (but keeps the file).
func (c *Conversation) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.Messages = make([]*schema.Message, 0)
	c.UpdatedAt = time.Now()
}

// Reset clears the conversation and deletes the file.
func (c *Conversation) Reset() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.Messages = make([]*schema.Message, 0)
	c.UpdatedAt = time.Now()

	// Delete the file
	if err := os.Remove(c.filePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete conversation file: %w", err)
	}

	return nil
}

// Save saves all messages to the file.
func (c *Conversation) Save() error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Ensure directory exists
	dir := filepath.Dir(c.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create conversation directory: %w", err)
	}

	// Create/truncate file
	file, err := os.Create(c.filePath)
	if err != nil {
		return fmt.Errorf("failed to create conversation file: %w", err)
	}
	defer file.Close()

	// Write all messages
	for _, msg := range c.Messages {
		data, err := json.Marshal(msg)
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}
		if _, err := file.Write(append(data, '\n')); err != nil {
			return fmt.Errorf("failed to write message: %w", err)
		}
	}

	return nil
}

// Count returns the number of messages.
func (c *Conversation) Count() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.Messages)
}

// FilePath returns the conversation file path.
func (c *Conversation) FilePath() string {
	return c.filePath
}
