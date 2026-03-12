// Package types provides common types for helloclaw.
package types

import (
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
)

// Message wraps Eino's schema.Message with channel metadata.
type Message struct {
	// Core Eino message
	*schema.Message

	// Metadata
	ID        string    `json:"id"`         // Message unique identifier
	ChannelID string    `json:"channel_id"` // Source channel
	Timestamp time.Time `json:"timestamp"`  // Received/generated time
}

// NewMessage creates a new Message with the given content and role.
func NewMessage(role schema.RoleType, content string, channelID string) *Message {
	return &Message{
		Message: &schema.Message{
			Role:    role,
			Content: content,
		},
		ID:        uuid.New().String(),
		ChannelID: channelID,
		Timestamp: time.Now(),
	}
}

// NewUserMessage creates a new user message.
func NewUserMessage(content string, channelID string) *Message {
	return NewMessage(schema.User, content, channelID)
}

// NewAssistantMessage creates a new assistant message.
func NewAssistantMessage(content string, channelID string) *Message {
	return NewMessage(schema.Assistant, content, channelID)
}

// NewSystemMessage creates a new system message.
func NewSystemMessage(content string) *Message {
	return NewMessage(schema.System, content, "system")
}

// Clone creates a copy of the message.
func (m *Message) Clone() *Message {
	return &Message{
		Message:   m.Message,
		ID:        m.ID,
		ChannelID: m.ChannelID,
		Timestamp: m.Timestamp,
	}
}

// ToSchemaMessage returns the underlying schema.Message.
func (m *Message) ToSchemaMessage() *schema.Message {
	return m.Message
}
