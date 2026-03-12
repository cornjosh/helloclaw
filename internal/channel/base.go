// Package channel provides message channel interfaces and implementations.
package channel

import (
	"context"
)

// MessageHandler handles messages from a channel.
type MessageHandler func(ctx context.Context, msg *Message) (*Message, error)

// Message is the channel-level message format.
type Message struct {
	// ID is the unique identifier for the message.
	ID string `json:"id"`

	// Content is the message content.
	Content string `json:"content"`

	// ChannelID is the source channel identifier.
	ChannelID string `json:"channel_id"`

	// Metadata contains channel-specific metadata.
	Metadata map[string]any `json:"metadata,omitempty"`
}

// Channel defines the interface for a message channel.
type Channel interface {
	// Name returns the channel's unique identifier.
	Name() string

	// Start starts the channel and begins listening for messages.
	Start(ctx context.Context) error

	// Stop stops the channel.
	Stop(ctx context.Context) error

	// SetHandler sets the message handler for this channel.
	// When the channel receives a message, it calls the handler.
	SetHandler(handler MessageHandler)
}

// Registry manages channel registration and lifecycle.
type Registry interface {
	// Register registers a channel.
	Register(channel Channel) error

	// Unregister removes a channel by name.
	Unregister(name string) error

	// Get retrieves a channel by name.
	Get(name string) (Channel, bool)

	// List returns all registered channels.
	List() []Channel

	// StartAll starts all registered channels.
	StartAll(ctx context.Context) error

	// StopAll stops all registered channels.
	StopAll(ctx context.Context) error
}

// defaultRegistry is the default implementation of Registry.
type defaultRegistry struct {
	channels map[string]Channel
}

// NewRegistry creates a new channel registry.
func NewRegistry() Registry {
	return &defaultRegistry{
		channels: make(map[string]Channel),
	}
}

// Register registers a channel.
func (r *defaultRegistry) Register(channel Channel) error {
	name := channel.Name()
	if _, exists := r.channels[name]; exists {
		return ErrChannelAlreadyExist
	}
	r.channels[name] = channel
	return nil
}

// Unregister removes a channel by name.
func (r *defaultRegistry) Unregister(name string) error {
	if _, exists := r.channels[name]; !exists {
		return ErrChannelNotFound
	}
	delete(r.channels, name)
	return nil
}

// Get retrieves a channel by name.
func (r *defaultRegistry) Get(name string) (Channel, bool) {
	channel, exists := r.channels[name]
	return channel, exists
}

// List returns all registered channels.
func (r *defaultRegistry) List() []Channel {
	channels := make([]Channel, 0, len(r.channels))
	for _, channel := range r.channels {
		channels = append(channels, channel)
	}
	return channels
}

// StartAll starts all registered channels.
func (r *defaultRegistry) StartAll(ctx context.Context) error {
	for _, channel := range r.channels {
		if err := channel.Start(ctx); err != nil {
			return err
		}
	}
	return nil
}

// StopAll stops all registered channels.
func (r *defaultRegistry) StopAll(ctx context.Context) error {
	var lastErr error
	for _, channel := range r.channels {
		if err := channel.Stop(ctx); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

// Error definitions for channel package.
var (
	// ErrChannelNotFound is returned when a channel is not found.
	ErrChannelNotFound = NewChannelError("channel not found")
	// ErrChannelAlreadyExist is returned when trying to register an existing channel.
	ErrChannelAlreadyExist = NewChannelError("channel already exists")
)

// ChannelError represents a channel-related error.
type ChannelError struct {
	Message string
}

// NewChannelError creates a new channel error.
func NewChannelError(message string) *ChannelError {
	return &ChannelError{Message: message}
}

// Error implements the error interface.
func (e *ChannelError) Error() string {
	return e.Message
}
