// Package memory provides memory management for conversations.
package memory

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/cloudwego/eino/schema"
	"github.com/cornjosh/helloclaw/pkg/errors"
)

// Manager manages conversations and memory files.
type Manager struct {
	workspaceDir    string
	sessionsDir     string
	markdownManager *MarkdownManager
	conversations   map[string]*Conversation
	maxWindowSize   int
	mu              sync.RWMutex
}

// ManagerConfig holds the configuration for the memory manager.
type ManagerConfig struct {
	// WorkspaceDir is the root workspace directory.
	WorkspaceDir string

	// MaxWindowSize is the maximum number of messages in the context window.
	MaxWindowSize int
}

// NewManager creates a new memory manager.
func NewManager(cfg *ManagerConfig) (*Manager, error) {
	if cfg == nil {
		return nil, fmt.Errorf("manager config is required")
	}

	if cfg.MaxWindowSize <= 0 {
		cfg.MaxWindowSize = 50
	}

	sessionsDir := filepath.Join(cfg.WorkspaceDir, "sessions")

	// Ensure directories exist
	if err := ensureDir(cfg.WorkspaceDir); err != nil {
		return nil, fmt.Errorf("failed to create workspace directory: %w", err)
	}
	if err := ensureDir(sessionsDir); err != nil {
		return nil, fmt.Errorf("failed to create sessions directory: %w", err)
	}

	return &Manager{
		workspaceDir:    cfg.WorkspaceDir,
		sessionsDir:     sessionsDir,
		markdownManager: NewMarkdownManager(cfg.WorkspaceDir),
		conversations:   make(map[string]*Conversation),
		maxWindowSize:   cfg.MaxWindowSize,
	}, nil
}

// GetOrCreateConversation gets or creates a conversation by ID.
func (m *Manager) GetOrCreateConversation(id string) (*Conversation, error) {
	m.mu.RLock()
	if conv, ok := m.conversations[id]; ok {
		m.mu.RUnlock()
		return conv, nil
	}
	m.mu.RUnlock()

	m.mu.Lock()
	defer m.mu.Unlock()

	// Double check after acquiring write lock
	if conv, ok := m.conversations[id]; ok {
		return conv, nil
	}

	// Load or create conversation
	filePath := filepath.Join(m.sessionsDir, id+".jsonl")
	conv, err := LoadConversation(filePath, m.maxWindowSize)
	if err != nil {
		return nil, fmt.Errorf("failed to load conversation: %w", err)
	}

	m.conversations[id] = conv
	return conv, nil
}

// AppendMessage appends a message to a conversation.
func (m *Manager) AppendMessage(convID string, msg *schema.Message) error {
	conv, err := m.GetOrCreateConversation(convID)
	if err != nil {
		return err
	}
	return conv.Append(msg)
}

// GetRecentMessages gets the recent messages for a conversation.
func (m *Manager) GetRecentMessages(convID string, limit int) ([]*schema.Message, error) {
	conv, err := m.GetOrCreateConversation(convID)
	if err != nil {
		return nil, err
	}

	if limit <= 0 {
		limit = m.maxWindowSize
	}

	messages := conv.GetMessages()
	if len(messages) <= limit {
		return messages, nil
	}

	return messages[len(messages)-limit:], nil
}

// GetAllMessages gets all messages for a conversation.
func (m *Manager) GetAllMessages(convID string) ([]*schema.Message, error) {
	conv, err := m.GetOrCreateConversation(convID)
	if err != nil {
		return nil, err
	}
	return conv.GetAllMessages(), nil
}

// ClearConversation clears a conversation.
func (m *Manager) ClearConversation(convID string) error {
	m.mu.RLock()
	conv, ok := m.conversations[convID]
	m.mu.RUnlock()

	if !ok {
		return errors.ErrConversationNotFound
	}

	conv.Clear()
	return nil
}

// ResetConversation resets a conversation and deletes the file.
func (m *Manager) ResetConversation(convID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	conv, ok := m.conversations[convID]
	if !ok {
		return errors.ErrConversationNotFound
	}

	if err := conv.Reset(); err != nil {
		return err
	}

	delete(m.conversations, convID)
	return nil
}

// GetSystemPrompt gets the system prompt from AGENTS.md.
func (m *Manager) GetSystemPrompt() (string, error) {
	return m.markdownManager.GetContent(MemoryFileAgents)
}

// GetIdentity gets the identity from IDENTITY.md.
func (m *Manager) GetIdentity() (string, error) {
	return m.markdownManager.GetContent(MemoryFileIdentity)
}

// GetSoul gets the soul/personality from SOUL.md.
func (m *Manager) GetSoul() (string, error) {
	return m.markdownManager.GetContent(MemoryFileSoul)
}

// GetUserPreferences gets the user preferences from USER.md.
func (m *Manager) GetUserPreferences() (string, error) {
	return m.markdownManager.GetContent(MemoryFileUser)
}

// GetLongTermMemory gets the long-term memory from MEMORY.md.
func (m *Manager) GetLongTermMemory() (string, error) {
	return m.markdownManager.GetContent(MemoryFileMemory)
}

// UpdateLongTermMemory updates the long-term memory.
func (m *Manager) UpdateLongTermMemory(content string) error {
	return m.markdownManager.SetFile(MemoryFileMemory, content)
}

// AppendToLongTermMemory appends content to the long-term memory.
func (m *Manager) AppendToLongTermMemory(content string) error {
	return m.markdownManager.AppendContent(MemoryFileMemory, content)
}

// GetFullSystemPrompt builds the full system prompt from all memory files.
func (m *Manager) GetFullSystemPrompt() (string, error) {
	var parts []string

	// Add identity
	if identity, err := m.GetIdentity(); err == nil && identity != "" {
		parts = append(parts, "## Identity\n"+identity)
	}

	// Add soul
	if soul, err := m.GetSoul(); err == nil && soul != "" {
		parts = append(parts, "## Personality\n"+soul)
	}

	// Add agent instructions
	if agents, err := m.GetSystemPrompt(); err == nil && agents != "" {
		parts = append(parts, "## Instructions\n"+agents)
	}

	// Add user preferences
	if user, err := m.GetUserPreferences(); err == nil && user != "" {
		parts = append(parts, "## User Preferences\n"+user)
	}

	// Add long-term memory
	if memory, err := m.GetLongTermMemory(); err == nil && memory != "" {
		parts = append(parts, "## Memory\n"+memory)
	}

	if len(parts) == 0 {
		return "", nil
	}

	result := "# System Context\n\n" + joinParts(parts)
	return result, nil
}

// SetSystemPrompt updates the AGENTS.md file.
func (m *Manager) SetSystemPrompt(content string) error {
	return m.markdownManager.SetFile(MemoryFileAgents, content)
}

// WorkspaceDir returns the workspace directory.
func (m *Manager) WorkspaceDir() string {
	return m.workspaceDir
}

// Close saves all conversations and cleans up.
func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var lastErr error
	for _, conv := range m.conversations {
		if err := conv.Save(); err != nil {
			lastErr = err
		}
	}

	return lastErr
}

// ensureDir ensures a directory exists.
func ensureDir(path string) error {
	return os.MkdirAll(path, 0755)
}

// joinParts joins string parts with newlines.
func joinParts(parts []string) string {
	return strings.Join(parts, "\n\n")
}

// compile-time check for interface compliance
var _ interface {
	GetOrCreateConversation(id string) (*Conversation, error)
	AppendMessage(convID string, msg *schema.Message) error
	GetRecentMessages(convID string, limit int) ([]*schema.Message, error)
	GetSystemPrompt() (string, error)
	GetLongTermMemory() (string, error)
	UpdateLongTermMemory(content string) error
} = (*Manager)(nil)
