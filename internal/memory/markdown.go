// Package memory provides memory management for conversations.
package memory

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// MemoryFile represents a markdown memory file.
type MemoryFile struct {
	Name    string    `json:"name"`
	Path    string    `json:"path"`
	Content string    `json:"content"`
	ModTime time.Time `json:"mod_time"`
}

// Predefined memory file names.
const (
	MemoryFileAgents   = "AGENTS"
	MemoryFileIdentity = "IDENTITY"
	MemoryFileSoul     = "SOUL"
	MemoryFileUser     = "USER"
	MemoryFileMemory   = "MEMORY"
)

// MarkdownManager manages markdown memory files.
type MarkdownManager struct {
	workspaceDir string
	cache        map[string]*MemoryFile
	mu           sync.RWMutex
}

// NewMarkdownManager creates a new markdown manager.
func NewMarkdownManager(workspaceDir string) *MarkdownManager {
	return &MarkdownManager{
		workspaceDir: workspaceDir,
		cache:        make(map[string]*MemoryFile),
	}
}

// GetFile reads a memory file.
func (m *MarkdownManager) GetFile(name string) (*MemoryFile, error) {
	m.mu.RLock()
	if cached, ok := m.cache[name]; ok {
		m.mu.RUnlock()
		return cached, nil
	}
	m.mu.RUnlock()

	// Load from disk
	path := m.getFilePath(name)
	content, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("memory file %s not found", name)
		}
		return nil, fmt.Errorf("failed to read memory file %s: %w", name, err)
	}

	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("failed to stat memory file %s: %w", name, err)
	}

	file := &MemoryFile{
		Name:    name,
		Path:    path,
		Content: string(content),
		ModTime: info.ModTime(),
	}

	// Cache the file
	m.mu.Lock()
	m.cache[name] = file
	m.mu.Unlock()

	return file, nil
}

// SetFile writes a memory file.
func (m *MarkdownManager) SetFile(name string, content string) error {
	path := m.getFilePath(name)

	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory for %s: %w", name, err)
	}

	// Write file
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write memory file %s: %w", name, err)
	}

	// Update cache
	file := &MemoryFile{
		Name:    name,
		Path:    path,
		Content: content,
		ModTime: time.Now(),
	}

	m.mu.Lock()
	m.cache[name] = file
	m.mu.Unlock()

	return nil
}

// GetContent reads just the content of a memory file.
func (m *MarkdownManager) GetContent(name string) (string, error) {
	file, err := m.GetFile(name)
	if err != nil {
		return "", err
	}
	return file.Content, nil
}

// AppendContent appends content to a memory file.
func (m *MarkdownManager) AppendContent(name string, content string) error {
	existing, err := m.GetContent(name)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	newContent := existing + "\n" + content
	return m.SetFile(name, strings.TrimSpace(newContent))
}

// DeleteFile deletes a memory file.
func (m *MarkdownManager) DeleteFile(name string) error {
	path := m.getFilePath(name)

	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete memory file %s: %w", name, err)
	}

	// Remove from cache
	m.mu.Lock()
	delete(m.cache, name)
	m.mu.Unlock()

	return nil
}

// Exists checks if a memory file exists.
func (m *MarkdownManager) Exists(name string) bool {
	path := m.getFilePath(name)
	_, err := os.Stat(path)
	return err == nil
}

// ClearCache clears the in-memory cache.
func (m *MarkdownManager) ClearCache() {
	m.mu.Lock()
	m.cache = make(map[string]*MemoryFile)
	m.mu.Unlock()
}

// Reload reloads a file from disk (bypassing cache).
func (m *MarkdownManager) Reload(name string) (*MemoryFile, error) {
	m.mu.Lock()
	delete(m.cache, name)
	m.mu.Unlock()
	return m.GetFile(name)
}

// getFilePath returns the full path for a memory file.
func (m *MarkdownManager) getFilePath(name string) string {
	// MEMORY.md is in the memory/ subdirectory
	if name == MemoryFileMemory {
		return filepath.Join(m.workspaceDir, "memory", name+".md")
	}
	return filepath.Join(m.workspaceDir, name+".md")
}

// ListFiles lists all memory files.
func (m *MarkdownManager) ListFiles() ([]*MemoryFile, error) {
	files := make([]*MemoryFile, 0)

	// Check predefined files
	for _, name := range []string{
		MemoryFileAgents,
		MemoryFileIdentity,
		MemoryFileSoul,
		MemoryFileUser,
	} {
		if m.Exists(name) {
			file, err := m.GetFile(name)
			if err != nil {
				continue
			}
			files = append(files, file)
		}
	}

	// Check MEMORY.md
	if m.Exists(MemoryFileMemory) {
		file, err := m.GetFile(MemoryFileMemory)
		if err == nil {
			files = append(files, file)
		}
	}

	return files, nil
}
