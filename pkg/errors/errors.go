// Package errors provides error types for helloclaw.
package errors

import "errors"

// Channel errors
var (
	// ErrChannelNotFound is returned when a channel is not found.
	ErrChannelNotFound = errors.New("channel not found")
	// ErrChannelAlreadyExist is returned when trying to register an existing channel.
	ErrChannelAlreadyExist = errors.New("channel already exists")
	// ErrChannelStartFailed is returned when a channel fails to start.
	ErrChannelStartFailed = errors.New("failed to start channel")
)

// Gateway errors
var (
	// ErrQueueFull is returned when the message queue is full.
	ErrQueueFull = errors.New("message queue is full")
	// ErrGatewayStopped is returned when trying to use a stopped gateway.
	ErrGatewayStopped = errors.New("gateway is stopped")
)

// Agent errors
var (
	// ErrMaxIterationsExceeded is returned when the agent exceeds max iterations.
	ErrMaxIterationsExceeded = errors.New("max iterations exceeded")
	// ErrModelNotConfigured is returned when the model is not configured.
	ErrModelNotConfigured = errors.New("model not configured")
	// ErrAgentNotInitialized is returned when the agent is not initialized.
	ErrAgentNotInitialized = errors.New("agent not initialized")
)

// Shell errors
var (
	// ErrCommandBlocked is returned when a command is blocked by security policy.
	ErrCommandBlocked = errors.New("command blocked by security policy")
	// ErrCommandTimeout is returned when a command execution times out.
	ErrCommandTimeout = errors.New("command execution timeout")
	// ErrWorkDirRestricted is returned when working directory is restricted.
	ErrWorkDirRestricted = errors.New("working directory restricted")
	// ErrEmptyCommand is returned when an empty command is provided.
	ErrEmptyCommand = errors.New("empty command")
)

// Memory errors
var (
	// ErrConversationNotFound is returned when a conversation is not found.
	ErrConversationNotFound = errors.New("conversation not found")
	// ErrMemoryFileNotFound is returned when a memory file is not found.
	ErrMemoryFileNotFound = errors.New("memory file not found")
	// ErrInvalidMessage is returned when a message is invalid.
	ErrInvalidMessage = errors.New("invalid message")
)

// Config errors
var (
	// ErrConfigNotFound is returned when the config file is not found.
	ErrConfigNotFound = errors.New("config file not found")
	// ErrConfigInvalid is returned when the config is invalid.
	ErrConfigInvalid = errors.New("invalid config")
	// ErrAPIKeyNotSet is returned when the API key is not set.
	ErrAPIKeyNotSet = errors.New("API key not set")
)

// ShellBlockedError contains details about a blocked command.
type ShellBlockedError struct {
	Command string
	Reason  string
}

// Error implements the error interface.
func (e *ShellBlockedError) Error() string {
	return "command blocked: " + e.Reason
}

// NewShellBlockedError creates a new ShellBlockedError.
func NewShellBlockedError(command, reason string) *ShellBlockedError {
	return &ShellBlockedError{
		Command: command,
		Reason:  reason,
	}
}
